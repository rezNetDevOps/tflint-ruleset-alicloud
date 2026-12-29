package rules

import (
	"testing"

	"github.com/hashicorp/hcl/v2"
	"github.com/terraform-linters/tflint-plugin-sdk/helper"
)

func Test_AlicloudInstancePreviousGenerationType(t *testing.T) {
	cases := []struct {
		Name     string
		Content  string
		Expected helper.Issues
	}{
		{
			Name: "previous generation",
			Content: `
resource "alicloud_instance" "web" {
  instance_type = "ecs.sn1ne.large"
}`,
			Expected: helper.Issues{
				{
					Rule:    NewAlicloudInstancePreviousGenerationTypeRule(),
					Message: `"ecs.sn1ne.large" is a previous generation instance type, use a current instance family`,
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 3, Column: 19},
						End:      hcl.Pos{Line: 3, Column: 36},
					},
				},
			},
		},
		{
			Name: "variable with default",
			Content: `
variable "instance_type" {
  type    = string
  default = "ecs.n1.small"
}

resource "alicloud_instance" "web" {
  instance_type = var.instance_type
}`,
			Expected: helper.Issues{
				{
					Rule:    NewAlicloudInstancePreviousGenerationTypeRule(),
					Message: `"ecs.n1.small" is a previous generation instance type, use a current instance family`,
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 8, Column: 19},
						End:      hcl.Pos{Line: 8, Column: 36},
					},
				},
			},
		},
		{
			Name: "current generation",
			Content: `
resource "alicloud_instance" "web" {
  instance_type = "ecs.g8i.large"
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "instance_type not set",
			Content: `
resource "alicloud_instance" "web" {
  instance_name = "web"
}`,
			Expected: helper.Issues{},
		},
	}

	rule := NewAlicloudInstancePreviousGenerationTypeRule()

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

func Test_isPreviousGeneration(t *testing.T) {
	cases := map[string]bool{
		"ecs.t1.small":            true,
		"ecs.gn5-c4g1.xlarge":     true,
		"ecs.t5-lc1m2.small":      true,
		"ecs.ebmre6-6t.52xlarge":  true,
		"ecs.vgn6i-m4.xlarge":     true,
		"ecs.vgn6i-m4-vws.xlarge": false,
		"ecs.ebmre6p.26xlarge":    false,
		"ecs.re6p-redis.large":    false,
		"ecs.g5ne.large":          false,
		"ecs.t6-c1m1.large":       false,
		"ecs.e-c1m1.large":        false,
		"ecs.n1":                  false,
		"rds.n1.small":            false,
		"":                        false,
	}

	for instanceType, expected := range cases {
		t.Run(instanceType, func(t *testing.T) {
			if got := isPreviousGeneration(instanceType); got != expected {
				t.Fatalf("got %t, want %t", got, expected)
			}
		})
	}
}
