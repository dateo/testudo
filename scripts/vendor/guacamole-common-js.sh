#!/bin/sh
# Vendors guacamole-common-js (the console's remote session client,
# docs/decisions/0046-managed-guacd.md) from Apache Guacamole's own source
# release, checked against the SHA-256 pinned here (Apache's
# guacamole-client-$VERSION.tar.gz.sha256): the modules concatenated,
# namespace first, as Apache's build bundles them, unmodified.
#
#   sh scripts/vendor/guacamole-common-js.sh
#
# writes internal/web/assets/vendor/guacamole-common.js and its LICENSE.
set -eu
VERSION=1.6.0
SHA256=81f9fd5a7b4377fb0ee295d0d4fec92e9667f2aafaa3d0ed8937f535deabdee4
URL=https://archive.apache.org/dist/guacamole/$VERSION/source/guacamole-client-$VERSION.tar.gz

root=$(cd "$(dirname "$0")/../.." && pwd)
out=$root/internal/web/assets/vendor
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
curl -sfL --retry 3 -o "$work/src.tgz" "$URL"
echo "$SHA256  $work/src.tgz" | sha256sum -c - >/dev/null
tar -xzf "$work/src.tgz" -C "$work" "guacamole-client-$VERSION/guacamole-common-js/src/main/webapp/modules" "guacamole-client-$VERSION/LICENSE"
mods=$work/guacamole-client-$VERSION/guacamole-common-js/src/main/webapp/modules
{
	printf '/* guacamole-common-js %s, Apache License 2.0 (LICENSE-guacamole-common-js.txt):\n   the modules of guacamole-client-%s concatenated, Namespace.js first. */\n' "$VERSION" "$VERSION"
	cat "$mods/Namespace.js"
	for f in $(ls "$mods"/*.js | LC_ALL=C sort); do
		[ "$(basename "$f")" = Namespace.js ] || cat "$f"
	done
} >"$out/guacamole-common.js"
cp "$work/guacamole-client-$VERSION/LICENSE" "$out/LICENSE-guacamole-common-js.txt"
echo "$out/guacamole-common.js"
