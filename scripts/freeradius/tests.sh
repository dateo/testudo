#!/bin/sh
# Runs the network access tests that need Testudo's FreeRADIUS build in
# Docker: radiusd -XC of every rendered case, MAB and EAP-TLS end to end
# against the decision API, the fail modes, accounting replay, CoA against
# FreeRADIUS as a NAS, and the radius tags against the build's
# dictionaries. Builds the package and images when they are missing.
# The real-kernel test (accounting into the identity sets) runs in
# scripts/netns-tests.sh (image: scripts/netns-image/build.sh).
set -eu
here=$(cd "$(dirname "$0")" && pwd)
cd "$here/../.."
ls dist/freeradius/ubuntu-24.04/testudo-freeradius_*.deb >/dev/null 2>&1 || "$here/build.sh" --target ubuntu-24.04 >/dev/null
run=$("$here/run-image.sh")
test=$("$here/test-image.sh")
TESTUDO_FREERADIUS_IMAGE=$run TESTUDO_FREERADIUS_TEST_IMAGE=$test \
	go test -count=1 ./internal/radrender/... ./internal/radstage ./internal/nac ./internal/radbuild
