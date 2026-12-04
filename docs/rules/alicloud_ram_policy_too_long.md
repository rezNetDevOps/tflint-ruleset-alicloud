# alicloud_ram_policy_too_long

Disallow custom RAM policy documents longer than 6,144 characters.

## Example

```hcl
resource "alicloud_ram_policy" "app" {
  policy_name     = "app"
  policy_document = jsonencode({
    Version = "1"
    Statement = [{
      Effect   = "Allow"
      Action   = local.app_actions # several hundred actions
      Resource = "*"
    }]
  })
}
```

```
$ tflint
1 issue(s) found:

Error: policy_document is 7099 characters long without whitespace, the limit is 6144 (alicloud_ram_policy_too_long)

  on main.tf line 3:
   3:   policy_document = jsonencode({
   4:     Version = "1"
   5:     Statement = [{
   6:       Effect   = "Allow"
   7:       Action   = local.app_actions # several hundred actions
   8:       Resource = "*"
   9:     }]
  10:   })

Reference: https://github.com/rezNetDevOps/tflint-ruleset-alicloud/blob/v0.1.0/docs/rules/alicloud_ram_policy_too_long.md
```

## Why

RAM limits a custom policy to 6,144 characters, and the limit cannot be raised.
The provider only checks that the document is valid JSON, so
`terraform validate` and `terraform plan` accept a document that is too long.
RAM rejects it when `terraform apply` creates or updates the policy.

The rule counts the document with all whitespace outside strings removed, so
indentation and line breaks never cause an issue. It checks `policy_document`
and the deprecated `document` argument. A document that is not known until
apply, such as one from the `alicloud_ram_policy_document` data source, is
skipped.

## How To Fix

Shorten the document. Use wildcards such as `oss:Get*` instead of listing each
action, or split the statements across two policies and attach both.

See [RAM limits](https://www.alibabacloud.com/help/en/ram/product-overview/limits/).
