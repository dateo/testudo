# Reference

* [Test coverage map](coverage-map.md) - An inventory of what Testudo can do, the tests that hold each capability, the layer each test is at, and what is missing.
* [Journeys: everything works together](journeys.md) - States: works, partly (some effects happen), broken (the effects that happen are wrong), missing (no effect beyond the first step).
* [Quarantined tests](quarantine.md) - A test that fails now and then is fixed or quarantined, never retried (docs/testing/adr-testing.md, T2): testutil.Quarantine(t, "<issue>") in Go, test.fixme(true, '<issue>') in tests/e2e.
