#!/bin/sh
# Runs the scale tests at an enterprise's size and prints their timings:
# rendering and loading a ruleset of thousands of rules and a set of half a
# million networks, reloading it after a list changed, the network-kind
# sets and the kernel memory they take, an intelligence index of two
# million ranges, and early-drop lists of a million networks.
#
#   TESTUDO_NETNS_IMAGE   image to use (as for netns-tests.sh)
set -eu
cd "$(git rev-parse --show-toplevel)"

TESTUDO_SCALE=1 go test -count=1 -run 'TestRenderAtScale|TestIndexAtScale' -v ./internal/fwrender ./internal/intel | grep -E 'rendered|ranges:|^(ok|FAIL|---)'

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
pattern='^(TestScaleOnARealKernel|TestListsAtScale|TestNetworkKindSetsMemory)$'
if [ "$(id -u)" = 0 ]; then
	TESTUDO_SCALE=1 TESTUDO_REQUIRE_NETNS=1 go test -count=1 -v -run "$pattern" ./internal/fwstage ./internal/xdp | grep -E 'rules,|networks:|network kinds:|^(ok|FAIL|---)'
	exit
fi
image=${TESTUDO_NETNS_IMAGE:-$(git config --get testudo.netnsImage 2>/dev/null || echo testudo-netns:12)}
for p in ./internal/fwstage ./internal/xdp; do
	CGO_ENABLED=0 go test -c -o "$tmp/$(basename "$p").test" "$p"
	docker run --rm --privileged --network none -e TESTUDO_SCALE=1 -e TESTUDO_REQUIRE_NETNS=1 -v "$tmp:/t:ro" "$image" \
		"/t/$(basename "$p").test" -test.run "$pattern" -test.count=1 -test.v 2>&1 | grep -E 'rules,|networks:|network kinds:|^(PASS|FAIL|---)'
done
