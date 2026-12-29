package rules

import (
	"testing"

	"github.com/hashicorp/hcl/v2"
	"github.com/terraform-linters/tflint-plugin-sdk/helper"
)

func Test_AlicloudSlbLoadBalancerDeprecated(t *testing.T) {
	cases := []struct {
		Name     string
		Content  string
		Expected helper.Issues
	}{
		{
			Name: "classic load balancer",
			Content: `
resource "alicloud_slb_load_balancer" "web" {
  load_balancer_name = "web"
}`,
			Expected: helper.Issues{
				{
					Rule:    NewAlicloudSlbLoadBalancerDeprecatedRule(),
					Message: `"alicloud_slb_load_balancer" creates a previous generation Classic Load Balancer, use an Application Load Balancer (ALB) or Network Load Balancer (NLB)`,
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 2, Column: 1},
						End:      hcl.Pos{Line: 2, Column: 44},
					},
				},
			},
		},
		{
			Name: "former resource name",
			Content: `
resource "alicloud_slb" "web" {
  name = "web"
}`,
			Expected: helper.Issues{
				{
					Rule:    NewAlicloudSlbLoadBalancerDeprecatedRule(),
					Message: `"alicloud_slb" creates a previous generation Classic Load Balancer, use an Application Load Balancer (ALB) or Network Load Balancer (NLB)`,
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 2, Column: 1},
						End:      hcl.Pos{Line: 2, Column: 30},
					},
				},
			},
		},
		{
			Name: "application and network load balancers",
			Content: `
resource "alicloud_alb_load_balancer" "web" {
  load_balancer_name = "web"
}

resource "alicloud_nlb_load_balancer" "tcp" {
  load_balancer_name = "tcp"
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "listener without a load balancer",
			Content: `
resource "alicloud_slb_listener" "web" {
  load_balancer_id = "lb-example"
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "data source",
			Content: `
data "alicloud_slb_load_balancers" "all" {
}`,
			Expected: helper.Issues{},
		},
	}

	rule := NewAlicloudSlbLoadBalancerDeprecatedRule()

	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			runner := helper.TestRunner(t, map[string]string{"resource.tf": tc.Content})

			if err := rule.Check(runner); err != nil {
				t.Fatalf("Unexpected error occurred: %s", err)
			}

			helper.AssertIssues(t, tc.Expected, runner.Issues)
		})
	}
}
