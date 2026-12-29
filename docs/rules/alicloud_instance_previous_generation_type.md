# alicloud_instance_previous_generation_type

Disallow previous generation ECS instance types.

This rule is disabled by default. Enable it in `.tflint.hcl`:

```hcl
rule "alicloud_instance_previous_generation_type" {
  enabled = true
}
```

## Example

```hcl
resource "alicloud_instance" "web" {
  image_id      = "ubuntu_22_04_x64_20G_alibase_20240130.vhd"
  instance_type = "ecs.sn1ne.large"
}
```

```
$ tflint
1 issue(s) found:

Warning: "ecs.sn1ne.large" is a previous generation instance type, use a current instance family (alicloud_instance_previous_generation_type)

  on main.tf line 3:
   3:   instance_type = "ecs.sn1ne.large"

Reference: https://github.com/rezNetDevOps/tflint-ruleset-alicloud/blob/v0.1.0/docs/rules/alicloud_instance_previous_generation_type.md
```

## Why

Alibaba Cloud lists some older instance families as retired and others as not
recommended. They run on older processors, and new instances may be unavailable
in your region or zone. Some retired families are still sold on the
international site, so a reported type can still work today.

The rule reports the families on both lists. It leaves out `gn7s`, which is not
recommended but is not an older generation.

## How To Fix

Pick a current family with the same ratio of vCPU to memory, for example `c8i`
in place of `sn1ne`, `g8i` in place of `sn2ne`, or `r8i` in place of `se1ne`:

```hcl
resource "alicloud_instance" "web" {
  image_id      = "ubuntu_22_04_x64_20G_alibase_20240130.vhd"
  instance_type = "ecs.c8i.large"
}
```

Check that the new type is available in your zone. If the instance already
exists, check that it can change to the new type before you apply.

See [Available instance families](https://www.alibabacloud.com/help/en/ecs/user-guide/overview-of-instance-families)
and [Retired ECS instance types](https://www.alibabacloud.com/help/en/ecs/user-guide/retired-instance-types).
