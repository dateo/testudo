#!/bin/sh
# Runs the console's browser tests with the browser and the console in a
# network namespace of their own, which has only loopback (#176).
#
#   sh scripts/e2e-isolated.sh [playwright test args]   default: --project=light
#
# Chromium aborts every request in flight when the host's network changes
# (net::ERR_NETWORK_CHANGED): a Docker network or container coming or
# going, a VPN or tunnel connecting. On a busy machine that broke specs at
# random. In a container with --network none the host's changes are not
# seen. The tests reach nothing but the console on 127.0.0.1 anyway.
#
# Needs Docker, Go and Node; the browser comes with Playwright's image of
# the version tests/e2e uses. make test-e2e runs the same tests without
# the container (GitHub's runners have a quiet network).
set -eu
cd "$(git rev-parse --show-toplevel)"
e2e=tests/e2e
[ $# -gt 0 ] || set -- --project=light

(cd "$e2e" && npm ci --no-audit --no-fund)
version=$(node -p "require('./$e2e/node_modules/@playwright/test/package.json').version")
image=mcr.microsoft.com/playwright:v$version-noble

# The console under test, built here: the image has no Go. Without cgo it
# runs on the image's libc (cgo is only the opt-in PAM build).
mkdir -p dist/e2e
CGO_ENABLED=0 go build -o dist/e2e/testudo ./cmd/testudo

exec docker run --rm --network none --init --shm-size=1g \
	--user "$(id -u):$(id -g)" -e HOME=/tmp -e CI="${CI:-}" \
	-e TESTUDO_E2E_BIN="$PWD/dist/e2e/testudo" \
	-v "$PWD":"$PWD" -w "$PWD/$e2e" \
	"$image" npx --no-install playwright test "$@"
