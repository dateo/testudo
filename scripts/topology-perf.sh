#!/bin/sh
# The topology's performance profile and budgets (ADR topology R6) on a
# throwaway console with the built-in fixtures: scripts/ui-topology-perf.mjs
# with TOPO_BUDGETS=fail. Needs tests/e2e's node_modules (make test-e2e
# installs them). TOPO_* variables pass through (TOPO_CPU_THROTTLE=4,
# TOPO_SOAK_MINUTES=60, ...).
set -eu
cd "$(git rev-parse --show-toplevel)"
dir=$(mktemp -d)
trap 'kill "$pid" 2>/dev/null || true; rm -rf "$dir"' EXIT
go build -o "$dir/testudo" ./cmd/testudo
port=$(python3 -c 'import socket; s=socket.socket(); s.bind(("127.0.0.1",0)); print(s.getsockname()[1])')
"$dir/testudo" web --listen "127.0.0.1:$port" --storage "$dir" --db "$dir/testudo.db" --privsep=false --topology-fixtures 2>"$dir/err" &
pid=$!
for _ in $(seq 1 100); do grep -q 'password: ' "$dir/err" 2>/dev/null && break; sleep 0.2; done
pw=$(sed -n 's/.*password: \([^ ]*\).*/\1/p' "$dir/err" | head -1)
[ -n "$pw" ] || { cat "$dir/err" >&2; exit 1; }
cd tests/e2e
TESTUDO_URL="http://127.0.0.1:$port" TESTUDO_PASSWORD="$pw" TOPO_BUDGETS=${TOPO_BUDGETS:-fail} TOPO_OUT=${TOPO_OUT:-$dir/out} \
	node ../../scripts/ui-topology-perf.mjs
