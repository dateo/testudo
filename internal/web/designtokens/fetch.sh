#!/bin/sh
# Copies the dateo tokens and IBM Plex from the released @dateo/tokens package:
# tokens.css and tokens.json into designtokens/dateo/ (the generator's input),
# the fonts into assets/fonts/. To update: raise VERSION, run this from
# internal/web/designtokens, then go generate ./internal/web. Never edit the copies.
set -eu
VERSION=0.1.1
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
(cd "$tmp" && npm pack --silent "@dateo/tokens@$VERSION" >/dev/null && tar xzf "dateo-tokens-$VERSION.tgz")
cp "$tmp/package/dist/tokens.css" "$tmp/package/dist/tokens.json" dateo/
echo "@dateo/tokens $VERSION" > dateo/VERSION
for f in "$tmp"/package/dist/fonts/*.woff2; do cp "$f" ../assets/fonts/; done
cp "$tmp/package/dist/fonts/OFL-IBM-Plex.txt" ../assets/fonts/LICENSE-ibm-plex.txt
