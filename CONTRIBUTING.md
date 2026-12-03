# Contributing to Testudo

Thank you for helping. Bug reports, fixes, documentation and tests are
all welcome.

## Reporting a bug

Open an issue with the **Bug report** template
(<https://github.com/dateo/testudo/issues/new?template=bug_report.yml>). It
asks for what makes a report useful:

- the Testudo version (`testudo version`), how it is installed (appliance
  image or Debian package) and whether it runs as a single node or an HA
  pair;
- where it happened: the console page, the wizard, the API route or the
  `testudo` command;
- what happened and what you expected; the error or the screen;
- the log lines around it (Logs & monitoring › Logs, or
  `journalctl -u testudo`), with addresses, names and keys you do not
  want public removed.

Security problems are not reported in public issues: see
[SECURITY.md](SECURITY.md). They go to a private GitHub security advisory.

## Proposing a change

1. For anything larger than a fix, open an issue first and describe the
   problem and the approach; that saves work on both sides.
2. Fork the repository and work on a branch. `main` only changes through
   pull requests.
3. Set up the hooks once: `git config core.hooksPath scripts/hooks`. They
   reject tooling attribution and run the flow-analysis baseline before a
   commit.
4. Build and test as described in [DEVELOPER.md](DEVELOPER.md) and
   [the testing guide](docs/development/testing/index.md): `go vet ./...`
   and `go test ./...` must pass, and `make ci` runs everything the
   project checks (vet, the documentation check, coverage and the browser
   tests). New behaviour comes with tests.
5. Update the documentation the change affects: the concepts under
   `docs/` (see [how the documentation is kept](docs/development/documentation.md)),
   then `make docs` and `make docs-check`.
6. Open a pull request against `main`. The maintainer reviews every pull
   request before it is merged.

## Rules for changes

- **Commit messages**: a conventional subject (`feat(nac): …`,
  `fix(webui): …`, `docs: …`), then why and how in plain sentences.
  Messages, comments and files describe the work only; the commit hooks
  reject notes or trailers crediting the tool that helped write them.
- **No binaries or secrets** in the repository: build artifacts come from
  `make` and the packaging scripts, credentials from the environment or
  files that `.gitignore` keeps out.
- **Licence**: Testudo is licensed under the Apache License 2.0
  ([LICENSE](LICENSE); attributions in [NOTICE](NOTICE)); the name and logo
  are governed by [TRADEMARKS.md](TRADEMARKS.md). By contributing you agree
  that your contribution is licensed under Apache-2.0. New source files
  start with the header in
  [COPYRIGHT_HEADER.txt](COPYRIGHT_HEADER.txt).
