#!/bin/sh
# The remote session test with a real guacd and sshd (internal/web,
# TestGuacdSession): builds the test image (test-image.sh) and the web
# package's test binary, puts the binary into an image on top of it and
# runs it there, next to guacd and sshd on the container's loopback, as on
# the appliance. scripts/ci-local.sh runs it.
set -eu
root=$(cd "$(dirname "$0")/../.." && pwd)
cd "$root"
base=$(sh scripts/guacd/test-image.sh)
ctx=$(mktemp -d "$root/dist/guacd-session.XXXXXX")
trap 'rm -rf "$ctx"' EXIT
CGO_ENABLED=0 go test -c -o "$ctx/web.test" ./internal/web
printf 'FROM %s\nCOPY web.test /usr/local/bin/web.test\n' "$base" >"$ctx/Dockerfile"
docker build -q -t testudo-guacd-session:local "$ctx" >/dev/null
docker run --rm -e TESTUDO_GUACD_LOG=/var/log/session-test.log testudo-guacd-session:local \
	sh -c 'start-daemons && cd /tmp && exec web.test -test.run "^TestGuacdSession$" -test.v -test.count=1'
