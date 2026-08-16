# Contributing

Thanks for improving `pcopy`.

## Setup

Install Go 1.22 or later, fork the repository, and create a focused branch.
The project intentionally uses only the Go standard library.

Before opening a pull request, run:

```sh
make check
```

Behavior changes should include tests. Keep default exclusions conservative:
a default rule affects every user, while a rule in `.pcopyignore` affects only
one project. New CLI behavior should also be documented in `README.md`.

## Reporting issues

Include your operating system, `pcopy --version`, the command used, the relevant
directory layout, and the expected and actual results. Do not attach secrets or
private project files.
