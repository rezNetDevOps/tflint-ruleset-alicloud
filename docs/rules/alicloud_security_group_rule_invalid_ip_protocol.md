# alicloud_security_group_rule_invalid_ip_protocol

Disallow `ip_protocol` values that the provider does not accept.

## Example

```hcl
resource "alicloud_security_group_rule" "ssh" {
  type              = "ingress"
  ip_protocol       = "TCP"
  port_range        = "22/22"
  security_group_id = alicloud_security_group.default.id
  cidr_ip           = "10.0.0.0/8"
}
```

```
$ tflint
1 issue(s) found:

Error: "TCP" is an invalid IP protocol, expected one of tcp, udp, icmp, icmpv6, gre, all (alicloud_security_group_rule_invalid_ip_protocol)

  on main.tf line 3:
   3:   ip_protocol       = "TCP"

Reference: https://github.com/rezNetDevOps/tflint-ruleset-alicloud/blob/v0.1.0/docs/rules/alicloud_security_group_rule_invalid_ip_protocol.md
```

## Why

The provider accepts only `tcp`, `udp`, `icmp`, `icmpv6`, `gre` and `all`, in
lowercase. A literal value outside that list fails `terraform validate`, but a
value that comes from a variable is not checked until `terraform plan`, which
needs credentials. This rule reports both without running Terraform.

The ECS API itself is more lenient, and accepts other cases and, in some
regions, protocol numbers. The provider does not, so neither does this rule.

An empty string is not reported. Modules often use it as the default of a
variable that the caller must set, and TFLint checks the module with that default.

## How To Fix

Use one of the lowercase protocol names:

```hcl
resource "alicloud_security_group_rule" "ssh" {
  type              = "ingress"
  ip_protocol       = "tcp"
  port_range        = "22/22"
  security_group_id = alicloud_security_group.default.id
  cidr_ip           = "10.0.0.0/8"
}
```

See [AuthorizeSecurityGroup](https://www.alibabacloud.com/help/en/ecs/developer-reference/api-ecs-2014-05-26-authorizesecuritygroup).
