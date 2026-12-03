---
type: Reference
title: "Quarantined tests"
description: "A test that fails now and then is fixed or quarantined, never retried (docs/testing/adr-testing.md, T2): testutil.Quarantine(t, \"<issue>\") in Go, test.fixme(true, '<issue>') in tests/e2e."
status: stable
tags: [development, testing, reference]
timestamp: "2026-11-26T15:36:04Z"
generated: { by: docs-agent/1, at: 2026-11-26T15:36:04Z }
---

# Quarantined tests

A test that fails now and then is fixed or quarantined, never retried
(docs/testing/adr-testing.md, T2): `testutil.Quarantine(t, "<issue>")` in
Go, `test.fixme(true, '<issue>')` in `tests/e2e`. Every one is listed here
with the issue that tracks it; `internal/testutil` fails when a
quarantined test is missing from this table or names no issue.
`TESTUDO_QUARANTINE=run` runs the Go ones anyway.

| Test | Where | Issue | Since |
| --- | --- | --- | --- |
