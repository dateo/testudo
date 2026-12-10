# One entry point for the tests (docs/testing/adr-testing.md, T4).
#
#   make test-fast     every pull request: vet, unit, golden, contract,
#                      completeness gates, generated-file staleness
#   make test-netns    real-kernel tests in the netns image
#   make test-e2e      browser tests, light (Chromium), with accessibility
#   make ci            what a pull request must pass, run locally (the
#                      repository has no paid CI runners: this is the gate)
#   make nightly       the rest: dark mode, visual, performance, scale
#   make test-all      both
#
# The browser tests need Node; their dependencies are installed into
# tests/e2e/node_modules from the lockfile and are never part of the product.

E2E := tests/e2e
NPX := cd $(E2E) && npx


.PHONY: ci nightly test-fast test-unit vet test-netns test-e2e test-e2e-isolated test-e2e-dark test-visual test-update-snapshots eval eval-record \
	test-perf test-scale coverage test-all e2e-deps docs docs-check docs-log docs-deps docs-stale diagrams diagram-delta

vet:
	go build ./...
	go vet ./...

test-unit:
	go test -count=1 ./...

test-fast: vet test-unit

test-netns:
	sh scripts/netns-tests.sh

e2e-deps:
	cd $(E2E) && npm ci --no-audit --no-fund

test-e2e: e2e-deps
	$(NPX) playwright test --project=light

# The same in a container with no network but loopback (#176).
test-e2e-isolated:
	sh scripts/e2e-isolated.sh

test-e2e-dark: e2e-deps
	$(NPX) playwright test --project=dark

test-visual: e2e-deps
	$(NPX) playwright test --project=visual

# The assistant against a live model (docs/decisions/0034-ai-assistant.md,
# AI7): make eval MODEL=http://lab-gpu:8000/v1 NAME=<model> CLASS=small
# [KEY=<file with the key>]. The summary goes to tests/assistant/results;
# a measure below the class's threshold fails. make ci runs the same
# scenarios against recordings (make eval-record) or a scripted model.
eval:
	TESTUDO_EVAL_URL=$(MODEL) TESTUDO_EVAL_MODEL=$(NAME) TESTUDO_EVAL_CLASS=$(CLASS) TESTUDO_EVAL_KEY=$(KEY) \
		go test -count=1 -timeout 4h -run TestLive -v ./internal/assistant/eval

eval-record:
	TESTUDO_EVAL_RECORD=1 $(MAKE) eval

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
# docs/development/testing/coverage-gates.txt.
coverage:
	rm -rf .coverage && mkdir -p .coverage/netns
	TESTUDO_COVERDIR=$(CURDIR)/.coverage/netns sh scripts/netns-tests.sh
	COVERAGE_OUT=$(CURDIR)/.coverage TESTUDO_COVERDIR=$(CURDIR)/.coverage/netns sh scripts/coverage-gate.sh

# The pull-request gate, locally: vet, unit, golden, contract and
# completeness tests, the real-kernel suite with coverage, the merged
# coverage gate and the browser tests with the accessibility check.
ci: vet docs-check coverage test-e2e

# The documentation bundle (docs/, prompt 18): index.md everywhere and the
# generated concepts; docs-check fails on what makes it invalid.
docs:
	go run ./internal/docgen/cmd/docgen generate

docs-check: docs-deps
	go run ./internal/docgen/cmd/docgen check
	sh scripts/diagrams.sh
	@if git rev-parse -q --verify origin/main >/dev/null; then go run ./internal/docgen/cmd/docgen review -since origin/main; fi

# Sets stale_after on the written concepts whose code changed after them
# (and clears it where the concept caught up).
docs-stale:
	go run ./internal/docgen/cmd/docgen stale -mark

# Archify at a pinned commit (scripts/docs-deps.sh), for the diagrams.
docs-deps:
	sh scripts/docs-deps.sh

# Renders docs/diagrams/*.json into docs/diagrams/rendered/; diagram-delta
# shows what a branch changed in the architecture diagrams.
diagrams: docs-deps
	sh scripts/diagrams.sh --render

diagram-delta: docs-deps
	sh scripts/diagrams.sh --delta origin/main

# Adds the concepts changed since origin/main to docs/log.md.
docs-log:
	go run ./internal/docgen/cmd/docgen log -since origin/main

# What a nightly run does; the performance budgets run three times and
# fail when two runs breach (QT4).
nightly: test-e2e-dark test-visual
	$(NPX) playwright test --project=perf
	@breaches=0; for i in 1 2 3; do sh scripts/topology-perf.sh || breaches=$$((breaches + 1)); done; \
		echo "performance runs over budget: $$breaches of 3"; [ $$breaches -lt 2 ]
	TESTUDO_LOGBENCH=1 go test -count=1 -run TestBenchmarkGate ./internal/logstore/
	sh scripts/scale-tests.sh

test-all: ci nightly
