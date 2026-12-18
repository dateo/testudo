# How-to

* [Persona QA: walk the console as each persona](persona-qa.md) - Seed the personas into a console, walk their tasks in a real browser, file one clean issue per finding, and rank the UI/UX per persona.
* [Run the real-kernel tests and the local CI in a VM](vm-tests.md) - Where neither root nor privileged containers are at hand, run the real-kernel tests or all of scripts/ci-local.sh as root in a Debian 13 live VM: scripts/vm-tests/prepare.sh makes the payload disk, guest.sh runs in the VM, results come back on the serial console and the payload.

# Reference

* [Test coverage map](coverage-map.md) - An inventory of what Testudo can do, the tests that hold each capability, the layer each test is at, and what is missing.
* [Journeys: everything works together](journeys.md) - States: works, partly (some effects happen), broken (the effects that happen are wrong), missing (no effect beyond the first step).
* [QA personas](personas.md) - The people (and machines) QA tests Testudo as: their job, how they reach Testudo, their account fixture, what they must and must not be able to do, and the journeys they own.
* [Quarantined tests](quarantine.md) - A test that fails now and then is fixed or quarantined, never retried (docs/testing/adr-testing.md, T2): testutil.Quarantine(t, "<issue>") in Go, test.fixme(true, '<issue>') in tests/e2e.
