# Configuration

Configure the plugin and its rules in `.tflint.hcl`.

## Plugin

```hcl
plugin "alicloud" {
  enabled = true
}
```

The `plugin` block has no options beyond the ones TFLint defines. See
[Configuring Plugins](https://github.com/terraform-linters/tflint/blob/master/docs/user-guide/plugins.md).

## Rules

Use a `rule` block to turn a rule on or off. The [rules index](rules/README.md)
shows which rules are enabled by default.

```hcl
rule "alicloud_provider_legacy_source" {
  enabled = true
}
```

These rules take options:

|Rule|Options|
| --- | --- |
|[alicloud_resource_missing_tags](rules/alicloud_resource_missing_tags.md)|`tags`, `exclude`|

TFLint exits with a non-zero status for any issue, including notices. To let
notices and warnings pass in CI, run `tflint --minimum-failure-severity=error`.
