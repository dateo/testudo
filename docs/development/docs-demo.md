---
type: How-to
title: "Retake the screenshots of the user guides"
description: "How the screenshots in docs/user/images are made: a throwaway console in an isolated container, filled with the made-up company Brightwater Logistics by seed.mjs, photographed by shots.mjs."
status: draft
tags: [documentation, screenshots, contributing]
sources:
  - id: seed
    resource: "https://github.com/dateo/testudo/blob/main/scripts/docs-demo/seed.mjs"
    title: "The demo data"
  - id: shots
    resource: "https://github.com/dateo/testudo/blob/main/scripts/docs-demo/shots.mjs"
    title: "The screenshots"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# Retake the screenshots of the user guides

The screenshots in [the user guides](../user/index.md) show a real
console filled with made-up data, so they show no real network, person or
company. `scripts/docs-demo/` makes them.

## The demo company

`seed.mjs` creates **Brightwater Logistics**, an invented company:[^seed]
three sites, ten zones, nine interfaces, eighteen hosts with host
groups, seventeen firewall rules, NAT and two published services, four
DHCP scopes, DNS records, twelve people in seven groups with two roles,
a WireGuard tunnel with eight peers, six privileged-access resources and
policies with requests in every state (active, pending, denied), NAC
roles, policies and two scopes, and about fifty devices for the
inventory. Addresses are private and documentation ranges, domains end
in `.example`, keys are placeholders. It goes through the API like any
client and finds what an earlier run made.

Requests for privileged access are made by the people themselves
(`alice.berg`, `dev.patel`, `carla.mendes`) and approved or denied by
`bob.hansen`, because nobody approves their own. The demo's password for
those four is in the script; the console is thrown away afterwards.

## Run it isolated

The console must not see the machine it runs on: its discovery, flows
and anomalies would show real neighbours, host names and traffic. Run it
in a container on a network of its own, with name lookups going nowhere:

```sh
CGO_ENABLED=0 go build -o scripts/docs-demo/.run/testudo ./cmd/testudo
docker network create docs-demo
D=$PWD/scripts/docs-demo/.run
docker run -d --name testudo-docs-demo --hostname fw-hq-01 --dns 192.0.2.53 \
  --network docs-demo -v "$PWD":"$PWD" -w "$D" alpine:3.22 \
  ./testudo web --listen 0.0.0.0:18778 --storage $D/store --db $D/store/testudo.db \
  --privsep=false --test-hooks --topology-fixtures --node-name fw-hq-01
docker logs testudo-docs-demo | grep password   # the first-run password
```

`--test-hooks` lets the scripts record observations and flows as the
engine would (`POST /api/test/observe`, `/api/test/live-push`); a release
build refuses it. Without privileges the node shows *degraded* and the
firewall page says its rules are not applied: that is the demo, and the
guides explain the note.

## Seed and photograph

Both scripts run in the Playwright image on the same network:

```sh
run() { docker run --rm --network docs-demo -v "$PWD":"$PWD" -w "$PWD" -e HOME=/tmp \
  -e TESTUDO_URL=http://testudo-docs-demo:18778 -e TESTUDO_PASSWORD=<password> \
  mcr.microsoft.com/playwright:v1.65.1-noble node "$@"; }
run scripts/docs-demo/seed.mjs
run scripts/docs-demo/shots.mjs            # all pictures
run scripts/docs-demo/shots.mjs traffic    # only some
```

`shots.mjs` opens each page from the menu, as a person would, at
1440 × 900 in the light theme, moves the pointer away and hides the
menu's *Recent* list, which changes with every page opened.[^shots] The
traffic picture pushes Brightwater's flows just before it is taken. The
Playwright version must match `tests/e2e/package.json`.

Clean up with `docker rm -f testudo-docs-demo && docker network rm docs-demo`.

## Add a picture

Add a line to the `shots` list in `shots.mjs` (file name, menu entry,
tab, and optionally a step before the picture), take it, and use it in
a guide with a sentence that says what it shows:
an image line whose alt text says what the picture shows, as the guides do.

# Citations

- `seed`: [The demo data](https://github.com/dateo/testudo/blob/main/scripts/docs-demo/seed.mjs)
- `shots`: [The screenshots](https://github.com/dateo/testudo/blob/main/scripts/docs-demo/shots.mjs)

[^seed]: The demo data
[^shots]: The screenshots
