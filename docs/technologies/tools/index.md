# Technology

* [Archify](archify.md) - The architecture diagrams: JSON sources rendered to deterministic HTML, validated and compared by make docs-check.
* [Debian packaging](debian-packaging.md) - The .deb packages Testudo ships: testudo and testudo-radius, with their dependencies, systemd units and AppArmor profiles.
* [Docker (the netns test image)](docker.md) - The privileged container the real-kernel tests run in.
* [Go](go.md) - The language and toolchain of Testudo: one static binary, no cgo except the opt-in PAM build.
* [GNU Make](make.md) - The entry point of the tests and the documentation: make ci is the gate before a push.
* [Mermaid](mermaid.md) - Diagrams written as text inside the Markdown, rendered by GitHub and most viewers.
* [Playwright and axe-core](playwright.md) - The browser tests of the console, with the accessibility check on every page.
