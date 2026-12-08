#!/bin/sh
# check-dependabot-alerts.sh — refuse a release while GitHub lists open
# Dependabot alerts for the canonical repository.
#
# govulncheck reads only the Go vulnerability database (vuln.go.dev). GitHub
# advisories that never reach it stay invisible to `make check`: the three
# go-jose v4 advisories behind v2.3.2 were open on GitHub from 2026-10-31,
# absent from vuln.go.dev, and v2.3.1 shipped past them. This gate reads the
# same alerts the repository's Security tab shows.
set -eu

unset GH_REPO GH_HOST

command -v gh >/dev/null 2>&1 || { echo "release-advisories: gh CLI not on PATH" >&2; exit 1; }

alerts=$(gh api --paginate 'repos/osauer/hyperserve/dependabot/alerts?state=open&per_page=100' \
  --jq '.[] | "#\(.number) \(.security_advisory.severity) \(.dependency.package.name) in \(.dependency.manifest_path): \(.security_advisory.summary)"') || {
  echo "release-advisories: could not read Dependabot alerts; refusing to release blind" >&2
  exit 1
}

if [ -n "$alerts" ]; then
  echo "release-advisories: open Dependabot alerts on osauer/hyperserve:" >&2
  printf '%s\n' "$alerts" >&2
  exit 1
fi

echo "release-advisories: no open Dependabot alerts"
