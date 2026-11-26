# One entry point for the tests (docs/testing/adr-testing.md, T4).
#
#   make test-fast     every pull request: vet, unit, golden, contract,
#                      completeness gates, generated-file staleness
#   make test-netns    real-kernel tests in the netns image
#   make test-e2e      browser tests, light (Chromium), with accessibility
#   make test-all      everything a nightly run does
#
# The browser tests need Node; their dependencies are installed into
# tests/e2e/node_modules from the lockfile and are never part of the product.

E2E := tests/e2e
NPX := cd $(E2E) && npx

.PHONY: test-fast test-unit vet test-netns test-audit test-e2e test-e2e-dark test-visual test-update-snapshots \
	test-perf test-scale coverage test-all e2e-deps

vet:
	go build ./...
	go vet ./...

test-unit:
	go test -count=1 ./...

test-fast: vet test-unit

test-netns:
	sh scripts/netns-tests.sh

# The tests the flow-counter audit wrote; they fail until its fixes land
# (docs/testing/flow-counters-audit.md). Not part of test-fast.
test-audit:
	go test -count=1 -tags audit ./internal/netops/ ./internal/fwrender/ ./internal/flows/ ./internal/ipfix/ ./internal/pam/ ./internal/capture/ ./internal/web/

e2e-deps:
	cd $(E2E) && npm ci --no-audit --no-fund

test-e2e: e2e-deps
	$(NPX) playwright test --project=light

test-e2e-dark: e2e-deps
	$(NPX) playwright test --project=dark

test-visual: e2e-deps
	$(NPX) playwright test --project=visual

# Baselines change only here; the review shows the diff images.
test-update-snapshots: e2e-deps
	$(NPX) playwright test --project=visual --update-snapshots

# Budgets: the browser's (topology, first render) and the log store's
# benchmark gate (ADR 0011).
test-perf: e2e-deps
	$(NPX) playwright test --project=perf
	sh scripts/topology-perf.sh
	TESTUDO_LOGBENCH=1 go test -count=1 -run TestBenchmarkGate ./internal/logstore/

test-scale:
	sh scripts/scale-tests.sh

# Unit coverage merged with the real-kernel suite's, against
# docs/testing/coverage-gates.txt.
coverage:
	rm -rf .coverage && mkdir -p .coverage/netns
	TESTUDO_COVERDIR=$(CURDIR)/.coverage/netns sh scripts/netns-tests.sh
	COVERAGE_OUT=$(CURDIR)/.coverage TESTUDO_COVERDIR=$(CURDIR)/.coverage/netns sh scripts/coverage-gate.sh

test-all: test-fast coverage test-e2e test-e2e-dark test-visual test-perf test-scale
