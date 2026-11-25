#!/bin/sh
# Watches upstream for what Testudo's FreeRADIUS build must follow (ADR R1,
# R2 in docs/design/nac/adr-nac.md): a newer 3.2 release (FreeRADIUS ships
# its security fixes as releases) means a new SOURCES and a rebuild; a 4.0
# release is the time to look at the radrender/v4 path. Exits 1 when the
# pinned release is behind, so a scheduled run turns red; prints what it
# found either way. Reads the release tags of the upstream repository.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
. "$here/../../packaging/freeradius/SOURCES"
repo=${FREERADIUS_REPO:-https://github.com/FreeRADIUS/freeradius-server.git}
tags=$(git ls-remote --tags --refs "$repo" 'release_3_2_*' 'release_4_*' | sed 's|.*refs/tags/||')
[ -n "$tags" ] || { echo "advisories: no release tags from $repo" >&2; exit 2; }
ver() { echo "$1" | sed 's/^release_//; s/_/./g'; }
newest=$(for t in $tags; do case $t in release_3_2_*) ver "$t" ;; esac; done | sort -V | tail -1)
four=$(for t in $tags; do case $t in release_4_*) ver "$t" ;; esac; done | sort -V | tail -1)
echo "pinned:        $VERSION ($TAG)"
echo "newest 3.2:    ${newest:-none}"
echo "newest 4.x:    ${four:-none (R2: move when 4.0.0 is stable)}"
status=0
if [ -n "$newest" ] && [ "$newest" != "$VERSION" ] && [ "$(printf '%s\n%s\n' "$VERSION" "$newest" | sort -V | tail -1)" = "$newest" ]; then
	echo "advisories: FreeRADIUS $newest is out; Testudo builds $VERSION. Read its release notes for security fixes," >&2
	echo "then update packaging/freeradius/SOURCES (tarball, SHA-256, tag, commit, date) and rebuild both targets." >&2
	status=1
fi
if [ -n "$four" ]; then
	echo "advisories: FreeRADIUS $four exists: see R2 (radrender/v4) once 4.0.0 is stable." >&2
fi
exit $status
