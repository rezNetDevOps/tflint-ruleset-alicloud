# alicloud_oss_bucket_invalid_name

Disallow `bucket` values that do not follow the OSS bucket naming rules.

## Example

```hcl
resource "alicloud_oss_bucket" "logs" {
  bucket = "App_Logs"
}
```

```
$ tflint
1 issue(s) found:

Error: "App_Logs" is an invalid bucket name, expected 3-63 lowercase letters, digits or hyphens, starting and ending with a letter or digit (alicloud_oss_bucket_invalid_name)

  on main.tf line 2:
   2:   bucket = "App_Logs"

Reference: https://github.com/rezNetDevOps/tflint-ruleset-alicloud/blob/v0.1.0/docs/rules/alicloud_oss_bucket_invalid_name.md
```

## Why

The provider only checks that `bucket` is 3 to 63 characters long, so
`terraform validate` and `terraform plan` accept names with uppercase letters,
underscores, dots or a leading hyphen. OSS rejects them when `terraform apply`
creates the bucket.

A bucket name can contain only lowercase letters, digits and hyphens, and must
start and end with a lowercase letter or a digit. This rule checks those rules
only. It does not check that the name is free, which OSS decides across all
accounts.

An empty string is not reported. Modules often use it as the default of a
variable that the caller must set, and TFLint checks the module with that default.

## How To Fix

Use lowercase letters, digits and hyphens:

```hcl
resource "alicloud_oss_bucket" "logs" {
  bucket = "app-logs"
}
```

See [Bucket naming conventions](https://www.alibabacloud.com/help/en/oss/user-guide/bucket-naming-conventions).
