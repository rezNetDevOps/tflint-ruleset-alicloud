# alicloud_slb_load_balancer_deprecated

Disallow Classic Load Balancer (CLB) resources.

This rule is disabled by default. Enable it in `.tflint.hcl`:

```hcl
rule "alicloud_slb_load_balancer_deprecated" {
  enabled = true
}
```

## Example

```hcl
resource "alicloud_slb_load_balancer" "web" {
  load_balancer_name = "web"
  address_type       = "internet"
}
```

```
$ tflint
1 issue(s) found:

Notice: "alicloud_slb_load_balancer" creates a previous generation Classic Load Balancer, use an Application Load Balancer (ALB) or Network Load Balancer (NLB) (alicloud_slb_load_balancer_deprecated)

  on main.tf line 1:
   1: resource "alicloud_slb_load_balancer" "web" {

Reference: https://github.com/rezNetDevOps/tflint-ruleset-alicloud/blob/v0.1.0/docs/rules/alicloud_slb_load_balancer_deprecated.md
```

## Why

Alibaba Cloud describes CLB as its previous generation load balancer and has
migration guides from CLB to ALB and NLB. CLB still works, and the provider
does not mark `alicloud_slb_load_balancer` as deprecated. Enable this rule if
you want new configurations to use ALB or NLB.

The rule also reports `alicloud_slb`, the former name of the same resource.

## How To Fix

Use `alicloud_alb_load_balancer` for HTTP and HTTPS traffic, or
`alicloud_nlb_load_balancer` for TCP and UDP traffic.

These are different resources with their own listeners and server groups, so
changing the resource type of an existing load balancer destroys it and creates
a new one. Follow the migration guides to move live traffic:
[CLB to ALB](https://www.alibabacloud.com/help/en/slb/application-load-balancer/migrate-services-from-a-layer-7-listener-of-clb-to-alb)
and [CLB to NLB](https://www.alibabacloud.com/help/en/slb/network-load-balancer/use-cases/manually-migrate-a-layer-4-clb-listener-to-nlb).

See the [Server Load Balancer selection guide](https://www.alibabacloud.com/help/en/slb/product-overview/slb-overview).
