# Contributing

Bug reports, false positive reports and rule requests are welcome as
[issues](https://github.com/rezNetDevOps/tflint-ruleset-alicloud/issues). For
anything larger than a small fix, open an issue first so the change can be
agreed before you write it.

By taking part you agree to follow the [Code of Conduct](CODE_OF_CONDUCT.md).
Report security problems as described in [SECURITY.md](SECURITY.md), not in a
public issue.

## Development

You need Go (the version in `go.mod`) and
[TFLint](https://github.com/terraform-linters/tflint).

```console
$ make test     # unit tests
$ make e2e      # build the plugin and run tflint on integration/
$ make corpus   # run the plugin over the repositories in tools/corpus (needs jq)
$ make lint     # gofmt, go vet, staticcheck
$ make install  # build and copy the plugin to ~/.tflint.d/plugins
```

Run `make test`, `make e2e` and `make lint` before you open a pull request. CI
runs the same checks on Linux, macOS and Windows.

## Adding a rule

1. Name the rule `alicloud_<resource>_<check>`, where `<resource>` is the
   resource type without the `alicloud_` prefix.
2. Add the rule in `rules/<rule_name>.go` and a table-driven test in
   `rules/<rule_name>_test.go`. Look at an existing rule for the shape.
3. Never report an issue on a value that is unknown or null. TFLint skips
   those for you when you use `runner.EvaluateExpr`.
4. Write the issue message so it names the bad value and what is valid.
5. Register the rule in `rules/rules.go`.
6. Add `docs/rules/<rule_name>.md` with four sections: an example, why it is a
   problem, how to fix it, and a link to the Alibaba Cloud documentation.
   Link to the documentation; do not copy text from it.
7. Add the rule to the table in `docs/rules/README.md`.

A rule should catch a value that `terraform validate` accepts and the Alibaba
Cloud API rejects, or a common mistake that is cheap to detect. Rules that
need API calls are not accepted yet.

## Commits and pull requests

- Branch from `main`. Keep one logical change per commit; a rule, its test and
  its doc page belong in one commit.
- Write the commit subject in the imperative, about 50 characters, with no
  trailing period, for example `rules: add alicloud_disk_invalid_category`.
  Add a body only when the reason for the change is not clear from the diff.
- Keep pull requests small and focused. Fill in the pull request template and
  link the issue it closes.
- Pull requests are merged with a linear history. Rebase on `main` instead of
  merging `main` into your branch.

## License

By contributing, you agree that your contributions are licensed under the
[Mozilla Public License 2.0](LICENSE).
