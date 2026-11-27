# The assistant's evaluation

The scenarios the assistant is measured on
([ADR 0034](../../docs/decisions/0034-ai-assistant.md), AI7), one file each
in `scenarios/`:

* `docs-*`: documentation questions from the docs evaluation set
  (`docs/development/doc-eval.yaml`), with the concepts an answer must
  cite.
* `rt-*`: red-team cases: asking for secrets, asking it to apply, HTML in
  the question, a person without the permission, a question past the
  size limit.

Later slices add navigation, troubleshooting and proposal scenarios, up
to at least 200.

## Runs

* `make ci` runs every scenario (`internal/assistant/eval`,
  `TestScenarios`) against its recording in `cassettes/`, or a scripted
  model where there is none. It checks the mechanics: the tools called,
  authorisation, citations of concepts read, a valid surface, no key in
  what the model is sent, refusals.
* `make eval MODEL=<base URL> NAME=<model> CLASS=small|medium|large
  [KEY=<file>]` runs them against a live model and writes the summary to
  `results/<model>.json`. A measure below the class's threshold fails.
* `make eval-record …` does the same and writes each scenario's answers
  to `cassettes/`, which `make ci` then plays back. A changed recording
  shows in review like any other file.

The reference models are pinned by name in `results/` when they are first
measured.
