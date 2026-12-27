# alicloud_resource_missing_tags

Require specific tags on every resource type that supports them.

This rule is disabled by default. Enable it in `.tflint.hcl` and list the tag
keys you require:

```hcl
rule "alicloud_resource_missing_tags" {
  enabled = true
  tags    = ["Env", "Owner"]
  exclude = ["alicloud_snapshot"] # optional
}
```

|Name|Description|Required|
| --- | --- | --- |
|`tags`|Tag keys that every resource must have. Keys are compared exactly, so `Env` and `env` are different.|yes|
|`exclude`|Resource types to skip.|no|

## Example

```hcl
resource "alicloud_vpc" "main" {
  vpc_name   = "main"
  cidr_block = "10.0.0.0/8"

  tags = {
    Env = "prod"
  }
}
```

```
$ tflint
1 issue(s) found:

Notice: alicloud_vpc.main is missing required tags: "Owner" (alicloud_resource_missing_tags)

  on main.tf line 5:
   5:   tags = {
   6:     Env = "prod"
   7:   }

Reference: https://github.com/rezNetDevOps/tflint-ruleset-alicloud/blob/v0.1.0/docs/rules/alicloud_resource_missing_tags.md
```

## Why

Tags are how you group resources by team, environment or cost center. A
resource without them drops out of those groups. The provider has no default
tags setting, so each resource must set its own.

The rule checks tag keys, not values. It skips a resource when its tag keys are
not known before apply, for example `tags = var.tags` with no value set.

## How To Fix

Add the missing keys. To avoid repeating them, keep the common tags in a local
value and merge it into each resource:

```hcl
locals {
  common_tags = {
    Env   = "prod"
    Owner = "network"
  }
}

resource "alicloud_vpc" "main" {
  vpc_name   = "main"
  cidr_block = "10.0.0.0/8"
  tags       = merge(local.common_tags, { Tier = "core" })
}
```

See [Best practices for tag design](https://www.alibabacloud.com/help/en/resource-management/tag/use-cases/best-practices-for-tag-design).
