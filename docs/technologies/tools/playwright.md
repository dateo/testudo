---
type: Technology
title: "Playwright and axe-core"
description: "The browser tests of the console, with the accessibility check on every page."
tech: tool:@playwright/test, tool:@axe-core/playwright
status: draft
tags: [testing, accessibility]
sources:
  - id: pkg
    resource: "https://github.com/dateo/testudo/blob/main/tests/e2e/package.json"
    title: "The browser tests' dependencies"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Playwright and axe-core

Playwright drives Chromium, Firefox and WebKit for end-to-end tests. axe-core finds accessibility violations in a rendered page.

## Why Testudo uses it

The console is the product for most users; it is tested in a real browser, in light and dark, with an accessibility gate.

## How Testudo uses it

`make test-e2e` installs the pinned versions from the lockfile into `tests/e2e/node_modules` and runs the light project; the dark, visual and performance projects run nightly.[^pkg]

On a workstation, `make test-e2e-isolated` (and `scripts/ci-local.sh`) runs the same tests in Playwright's container image with `--network none`. Chromium cancels every request in flight when the host's network changes (`net::ERR_NETWORK_CHANGED`: a Docker network or a VPN coming or going), which failed specs at random (#176). In the container's own network namespace, with only loopback, the host's changes are not seen. A failed spec names the requests the page lost and why.

## Debugging

- `npx playwright test --project=light --debug` (in `tests/e2e`) steps through a test.
- `npx playwright show-report` opens the last run's report with traces.

## Upstream

- [Playwright](https://playwright.dev/)
- [axe-core](https://github.com/dequelabs/axe-core)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `@playwright/test` | 1.65.1 | see the package | `tests/e2e/package.json` |
| `@axe-core/playwright` | 4.11.0 | see the package | `tests/e2e/package.json` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `pkg`: [The browser tests' dependencies](https://github.com/dateo/testudo/blob/main/tests/e2e/package.json)

[^pkg]: The browser tests' dependencies
