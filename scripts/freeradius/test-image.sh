#!/bin/sh
# Builds testudo-freeradius-test:<version>: the runtime image plus
# eapol_test (Ubuntu's eapoltest), for the end-to-end tests of network
# access (internal/radstage, TESTUDO_FREERADIUS_TEST_IMAGE).
set -eu
here=$(cd "$(dirname "$0")" && pwd)
run=$("$here/run-image.sh")
tag=$(echo "$run" | sed 's/-run:/-test:/')
printf 'FROM %s\nRUN apt-get update && apt-get install -y --no-install-recommends eapoltest && rm -rf /var/lib/apt/lists/*\n' "$run" |
	docker build -q -t "$tag" - >/dev/null
echo "$tag"
