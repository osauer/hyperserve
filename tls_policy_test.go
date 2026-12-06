package hyperserve

import (
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/mldsa"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// TestTLSKeyExchangePolicy drives real handshakes against the server's TLS
// configuration: capable clients get a hybrid post-quantum key exchange in
// both modes, classical clients still connect, and TLS 1.2 is refused.
func TestTLSKeyExchangePolicy(t *testing.T) {
	for _, mode := range []struct {
		name    string
		options []Option
	}{
		{"default", nil},
		{"WithFIPSMode", []Option{WithFIPSMode()}},
	} {
		t.Run(mode.name, func(t *testing.T) {
			app, err := New(mode.options...)
			if err != nil {
				t.Fatal(err)
			}
			server := httptest.NewUnstartedServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
			server.TLS = app.tlsConfig()
			server.Config.ErrorLog = log.New(io.Discard, "", 0)
			server.StartTLS()
			defer server.Close()

			dial := func(adjust func(*tls.Config)) (tls.ConnectionState, error) {
				client := server.Client().Transport.(*http.Transport).TLSClientConfig.Clone()
				adjust(client)
				conn, err := tls.Dial("tcp", server.Listener.Addr().String(), client)
				if err != nil {
					return tls.ConnectionState{}, err
				}
				defer conn.Close()
				// The client's handshake returns before the server has counted
				// it. Wait for a response so the count below is settled.
				if _, err := io.WriteString(conn, "GET / HTTP/1.0\r\n\r\n"); err != nil {
					return tls.ConnectionState{}, err
				}
				if _, err := io.ReadAll(conn); err != nil {
					return tls.ConnectionState{}, err
				}
				return conn.ConnectionState(), nil
			}

			state, err := dial(func(*tls.Config) {})
			if err != nil {
				t.Fatalf("current client: %v", err)
			}
			if state.Version != tls.VersionTLS13 || !postQuantumKeyExchange(state.CurveID) {
				t.Errorf("current client negotiated %s with %v, want TLS 1.3 with a post-quantum hybrid",
					tls.VersionName(state.Version), state.CurveID)
			}

			state, err = dial(func(c *tls.Config) { c.CurvePreferences = []tls.CurveID{tls.CurveP256} })
			if err != nil {
				t.Fatalf("classical P-256 client must still connect: %v", err)
			}
			if state.CurveID != tls.CurveP256 {
				t.Errorf("classical client negotiated %v, want P-256", state.CurveID)
			}

			// Plain X25519 is what WithFIPSMode removes.
			_, err = dial(func(c *tls.Config) { c.CurvePreferences = []tls.CurveID{tls.X25519} })
			if fips := app.options.FIPSMode; (err != nil) != fips {
				t.Errorf("X25519-only client with FIPSMode=%v: err = %v", fips, err)
			}
			wantClassical := uint64(2)
			if app.options.FIPSMode {
				wantClassical = 1
			}

			if state, err = dial(func(c *tls.Config) { c.MaxVersion = tls.VersionTLS12 }); err == nil {
				t.Errorf("TLS 1.2 client connected with %s", tls.CipherSuiteName(state.CipherSuite))
			}

			if pq, classical := app.TLSKeyExchanges(); pq != 1 || classical != wantClassical {
				t.Errorf("TLSKeyExchanges() = %d post-quantum, %d classical; want 1 and %d", pq, classical, wantClassical)
			}

			// A resumed session is a handshake too and must be counted.
			resuming := server.Client().Transport.(*http.Transport).TLSClientConfig.Clone()
			resuming.ClientSessionCache = tls.NewLRUClientSessionCache(1)
			client := &http.Client{Transport: &http.Transport{TLSClientConfig: resuming, DisableKeepAlives: true}}
			for i := range 2 {
				resp, err := client.Get(server.URL)
				if err != nil {
					t.Fatalf("request %d: %v", i, err)
				}
				resp.Body.Close()
				if resp.TLS.DidResume != (i == 1) {
					t.Fatalf("request %d: DidResume = %v", i, resp.TLS.DidResume)
				}
			}
			if pq, _ := app.TLSKeyExchanges(); pq != 3 {
				t.Errorf("post-quantum handshakes after a resumed session = %d, want 3", pq)
			}
		})
	}
}

// TestRunChecksCertificateKey proves Run refuses a certificate key that no
// current client accepts instead of starting and failing each handshake.
func TestRunChecksCertificateKey(t *testing.T) {
	for _, tt := range []struct {
		name     string
		generate func() (crypto.Signer, error)
		accepted bool
	}{
		{"RSA-1024", func() (crypto.Signer, error) { return rsa.GenerateKey(rand.Reader, 1024) }, false},
		{"P-224", func() (crypto.Signer, error) { return ecdsa.GenerateKey(elliptic.P224(), rand.Reader) }, false},
		{"RSA-2048", func() (crypto.Signer, error) { return rsa.GenerateKey(rand.Reader, 2048) }, true},
		{"P-256", func() (crypto.Signer, error) { return ecdsa.GenerateKey(elliptic.P256(), rand.Reader) }, true},
		{"ML-DSA-65", func() (crypto.Signer, error) { return mldsa.GenerateKey(mldsa.MLDSA65()) }, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			key, err := tt.generate()
			if err != nil {
				t.Skipf("this toolchain cannot generate the key: %v", err)
			}
			certFile, keyFile, _ := writeTestCertificateFor(t, key)
			probe, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Skipf("skipping: unable to reserve a loopback address (%v)", err)
			}
			addr := probe.Addr().String()
			probe.Close()

			srv, err := New(WithTLS(certFile, keyFile))
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			srv.options.TLSAddr = addr
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			runErr := make(chan error, 1)
			go func() { runErr <- srv.Run(ctx) }()

			deadline := time.After(2 * time.Second)
			for !srv.isRunning.Load() {
				select {
				case err := <-runErr:
					if tt.accepted {
						t.Fatalf("Run refused an acceptable key: %v", err)
					}
					if err == nil {
						t.Fatal("Run returned nil for a weak key")
					}
					t.Logf("refused: %v", err)
					return
				case <-deadline:
					t.Fatal("server neither started nor failed")
				case <-time.After(time.Millisecond):
				}
			}
			if !tt.accepted {
				t.Error("server started with a weak certificate key")
			}
			cancel()
			if err := <-runErr; err != nil {
				t.Errorf("Run shutdown: %v", err)
			}
		})
	}
}
