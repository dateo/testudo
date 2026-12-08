#!/bin/sh
# Runs every real-kernel integration test (network namespaces, nftables) and
# fails if one of them cannot run. As root they run natively; otherwise the
# statically linked test binaries run in a throwaway privileged container
# without network (see scripts/netns-image/Dockerfile).
#
#   TESTUDO_NETNS_IMAGE   image to use (default: git config testudo.netnsImage,
#                         then testudo-netns:12)
#   TESTUDO_COVERDIR      write coverage there (go tool covdata format), for
#                         scripts/coverage-gate.sh
#
# The tests are found, not listed (internal/testnet/kerneltests): a test
# that calls testnet.Isolate, is named TestNetns..., or is marked
# //testudo:netns runs here; a test that needs the kernel and is none of
# these fails the unit tests.
set -eu
cd "$(git rev-parse --show-toplevel)"

found=$(go run ./internal/testnet/kerneltests/list)
pkgs=$(echo "$found" | sed -n 's/^pkgs //p')
pattern=$(echo "$found" | sed -n 's/^pattern //p')
[ -n "$pkgs" ] && [ -n "$pattern" ] || { echo "netns-tests: no real-kernel tests found" >&2; exit 1; }
cover=""
covmount=""
if [ -n "${TESTUDO_COVERDIR:-}" ]; then
	mkdir -p "$TESTUDO_COVERDIR"
	TESTUDO_COVERDIR=$(cd "$TESTUDO_COVERDIR" && pwd)
	cover="-cover -coverpkg=./..."
	covmount="-v $TESTUDO_COVERDIR:/cov -e GOCOVERDIR=/cov"
fi

# The test binaries live under dist/ (git-ignored): a Docker daemon behind
# a gate that mounts only the repository's own paths reaches them there.
mkdir -p dist
tmp=$(mktemp -d "$PWD/dist/netns-tests.XXXXXX")
trap 'rm -rf "$tmp"' EXIT
# The end-to-end test drives the real binary with privilege separation.
# shellcheck disable=SC2086
CGO_ENABLED=0 go build $cover -o "$tmp/testudo" ./cmd/testudo
# The XDP program loads with the capabilities the packaged unit grants.
cp packaging/systemd/testudo.service "$tmp/testudo.service"

if [ "$(id -u)" = 0 ]; then
	gocov=""
	[ -n "$cover" ] && gocov="-args -test.gocoverdir=$TESTUDO_COVERDIR"
	# shellcheck disable=SC2086
	GOCOVERDIR=${TESTUDO_COVERDIR:-} TESTUDO_REQUIRE_NETNS=1 TESTUDO_E2E_BIN="$tmp/testudo" TESTUDO_SERVICE_UNIT="$tmp/testudo.service" go test $cover -count=1 -run "$pattern" $pkgs $gocov
	exit
fi

image=${TESTUDO_NETNS_IMAGE:-$(git config --get testudo.netnsImage 2>/dev/null || echo testudo-netns:12)}
if ! docker image inspect "$image" >/dev/null 2>&1; then
	echo "netns-tests: image $image not found; build it with:" >&2
	echo "  sh scripts/netns-image/build.sh" >&2
	exit 1
fi
for p in $pkgs; do
	# shellcheck disable=SC2086
	CGO_ENABLED=0 go test -c $cover -o "$tmp/$(basename "$p").test" "$p"
done
for bin in "$tmp"/*.test; do
	gocov=""
	[ -n "$cover" ] && gocov="-test.gocoverdir=/cov"
	# shellcheck disable=SC2086
	docker run --rm --privileged --network none $covmount -e TESTUDO_REQUIRE_NETNS=1 -e TESTUDO_E2E_BIN=/t/testudo -e TESTUDO_SERVICE_UNIT=/t/testudo.service -v "$tmp:/t:ro" "$image" \
		"/t/$(basename "$bin")" -test.run "$pattern" -test.count=1 $gocov >"$tmp/log" 2>&1 || {
		cat "$tmp/log" >&2
		echo "netns-tests: FAILED in $(basename "$bin")" >&2
		exit 1
	}
	echo "netns-tests: ok $(basename "$bin" .test)"
done
