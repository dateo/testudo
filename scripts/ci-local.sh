#!/bin/sh
# Runs the CI of .github/workflows/ci.yml on this machine, the same steps in
# the same order, so a pull request need not wait for GitHub's runners.
#
#   sh scripts/ci-local.sh [job ...]     jobs: freeradius guacd test e2e (default: all)
#
# Needs: Go, Docker (privileged containers for the real-kernel tests and
# the systemd container) and Node 22; run it as yourself, not with sudo.
# apparmor_parser is used when installed. Logs go to
# dist/ci-local/<step>.log; the summary at the end names each step.
set -u
cd "$(git rev-parse --show-toplevel)"
out=dist/ci-local
mkdir -p "$out"
jobs=${*:-freeradius guacd test e2e}
summary=""
failed=0
step() { # step <name> <command...>
	name=$1; shift
	printf '== %s ... ' "$name"
	start=$(date +%s)
	if "$@" >"$out/$name.log" 2>&1; then r=PASS; else r=FAIL; failed=1; fi
	t=$(( $(date +%s) - start ))
	echo "$r (${t}s)"
	[ "$r" = FAIL ] && tail -25 "$out/$name.log" | sed 's/^/   | /'
	summary="$summary
$r  $name (${t}s)"
}
has() { case " $jobs " in *" $1 "*) true ;; *) false ;; esac; }

if has freeradius; then
	for target in ubuntu-24.04 debian-12 debian-13; do
		step "freeradius-$target-build" sh scripts/freeradius/build.sh --check-tag --target "$target"
		step "freeradius-$target-manifest" git diff --exit-code "internal/radbuild/manifest-$target.json"
	done
	step freeradius-tests sh scripts/freeradius/tests.sh
	if command -v apparmor_parser >/dev/null 2>&1; then
		step freeradius-apparmor apparmor_parser -Q -K -T packaging/freeradius/apparmor
	else
		echo "== freeradius-apparmor: skipped (no apparmor_parser)"
	fi
	step freeradius-unit sh -c 'docker image inspect golang:1.25-bookworm >/dev/null 2>&1 || docker pull -q golang:1.25-bookworm; sh scripts/build-deb.sh && sh scripts/freeradius/unit-test.sh'
fi

if has guacd; then
	# Remote sessions (ADR 0046): Testudo's guacd from the signed release,
	# and a session through it to a real sshd with the grant's certificate,
	# cut when the grant ends.
	step guacd-debian-13-build sh scripts/guacd/build.sh --target debian-13
	step guacd-session sh scripts/guacd/session-test.sh
fi

if has test; then
	step test-commit-messages sh -c 'for c in $(git rev-list origin/main..HEAD); do git log -1 --format=%B "$c" > /tmp/ci-local-msg; sh scripts/hooks/commit-msg /tmp/ci-local-msg || { echo "in commit $c"; exit 1; }; done'
	# A tools tree that mkosi left as root (scripts/build-appliance.sh with
	# sudo) lies in the Go module, and go build ./... cannot read it.
	for d in packaging/*/mkosi.tools; do
		if [ -d "$d" ] && [ "$(stat -c %u "$d")" = 0 ]; then
			echo "== note: $d belongs to root (mkosi with sudo) and stops go build ./...: sudo rm -rf $d $d.manifest"
		fi
	done
	step test-build-vet sh -c 'go build ./... && go vet ./...'
	rm -rf .coverage
	step test-unit sh -c 'mkdir -p .coverage/unit && go test -count=1 -cover ./... -args -test.gocoverdir="$PWD/.coverage/unit"'
	step test-netns sh -c 'sh scripts/netns-image/build.sh && TESTUDO_COVERDIR="$PWD/.coverage/netns" sh scripts/netns-tests.sh'
	step test-coverage-gate sh -c 'COVERAGE_OUT="$PWD/.coverage" COVERAGE_SKIP_UNIT=1 TESTUDO_COVERDIR="$PWD/.coverage/netns" sh scripts/coverage-gate.sh'
fi

if has e2e; then
	# In a network namespace of its own: the host's network changes do not
	# reach the browser (#176).
	step e2e sh scripts/e2e-isolated.sh
fi

echo "
== summary (logs in $out/)$summary"
exit $failed
