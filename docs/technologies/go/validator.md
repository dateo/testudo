---
type: Technology
title: "validator"
description: "Field validation of the configuration model's objects."
tech: go:github.com/go-playground/validator/v10
status: draft
tags: [model, validation]
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/"
    title: "The configuration model"
timestamp: "2026-11-27T12:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T12:00:00Z }
---

# validator

go-playground/validator checks struct fields against tags (`required`, `cidr`, `min`, ...).

## Why Testudo uses it

Every object of the model is validated before it is committed; declaring the rules on the fields keeps them next to the data.

## How Testudo uses it

The model's generated types carry validation tags; cross-object rules (references, conflicts) are Testudo's own code.[^model] See the [data model kinds](../../model/index.md).

## Debugging

- A refused change names the field and the rule in the API's error.

## Upstream

- [validator](https://github.com/go-playground/validator)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `github.com/go-playground/validator/v10` | v10.27.0 | MIT | `go.mod` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `model`: [The configuration model](https://github.com/dateo/testudo/blob/main/internal/model/)

[^model]: The configuration model
