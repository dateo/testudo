# Directories

* [personas](personas/) - 1 concepts

# Component

* [internal/testutil/golden](golden.md) - Package golden compares rendered output with files under testdata/ so a change to a renderer shows up in review as a diff of what it produces.
* [internal/testutil/goldencase](goldencase.md) - Package goldencase runs a renderer over cases laid out as files (docs/decisions/0027-test-architecture.md, T1 layer 2):
* [internal/testutil/personas](personas.md) - Package personas loads the QA personas of docs/development/testing/personas.md into a model store: the fixture world's sites, the built-in roles, the personas' own roles and one user object per persona that signs in.
