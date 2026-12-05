---
type: How-to
title: "Run Testudo in a container for API tests"
description: "The published image ghcr.io/dateo/testudo for the acceptance tests of API clients (Terraform provider, Ansible collection): tags, the headless start, a token over the control socket."
status: draft
tags: [api, testing, container]
sources:
  - id: dockerfile
    resource: "https://github.com/dateo/testudo/blob/main/scripts/netns-image/Dockerfile"
    title: "The image (stage testudo)"
  - id: build
    resource: "https://github.com/dateo/testudo/blob/main/scripts/container-image/build.sh"
    title: "The image's build"
  - id: workflow
    resource: "https://github.com/dateo/testudo/blob/main/.github/workflows/image.yml"
    title: "The image workflow"
timestamp: "2026-12-05T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-05T00:00:00Z }
---

# Run Testudo in a container for API tests

API clients such as the Terraform provider and the Ansible collection run
their acceptance tests against a real Testudo, pinned to the commit their
`openapi.json` came from. The image `ghcr.io/dateo/testudo` is that
Testudo: the binary, the daemons the stages drive (nftables, FRR, Kea,
Unbound, strongSwan, keepalived and the others of the test image) and
Testudo's FreeRADIUS.[^dockerfile] It is for tests, not for running a
firewall.

## Tags

- `sha-<commit>`: the first 12 digits of the commit, for every build.
- `v…`: a release tag.

Images are built for each release tag, and by hand for any commit
(Actions › image › Run workflow, with the commit).[^workflow] A run also
keeps the static binary (`testudo-linux-amd64`) as an artifact. The image
is linux/amd64 only.

## Start it

```sh
docker run -d --name testudo --cap-add NET_ADMIN -p 8443:8443 \
  ghcr.io/dateo/testudo:sha-<commit>
```

Use `--cap-add NET_ADMIN` and the container's own network namespace, not
`--network host`: the stages load nftables only inside the container. The
default command is

```text
testudo web --listen 0.0.0.0:8443 --tls-auto --storage /var/lib/testudo \
  --db /var/lib/testudo/testudo.db --allow-netops-write --default-data none
```

with a self-signed certificate. `/readyz` answers once the node is ready.

## Get a token without the first password

The control socket acts as `host-root`, so a token comes without reading
the first administrator's password from the log:

```sh
docker exec testudo curl -s --unix-socket /var/lib/testudo/control.sock \
  -X POST -H 'Content-Type: application/json' \
  -d '{"name":"acceptance","permissions":["*:write"],"ttl_hours":24}' http://x/api/v1/tokens
```

The image has no `curl`; use one in a sidecar that shares the volume, or
`docker exec` any client that speaks HTTP over a Unix socket.

## Build it locally

`scripts/container-image/build.sh <image:tag>` builds the same image from
the working tree. It builds Testudo's FreeRADIUS for Debian 12 first when
`dist/` has none.[^build]

# Citations

- `dockerfile`: [The image (stage testudo)](https://github.com/dateo/testudo/blob/main/scripts/netns-image/Dockerfile)
- `build`: [The image's build](https://github.com/dateo/testudo/blob/main/scripts/container-image/build.sh)
- `workflow`: [The image workflow](https://github.com/dateo/testudo/blob/main/.github/workflows/image.yml)

[^dockerfile]: The image (stage testudo)
[^build]: The image's build
[^workflow]: The image workflow
