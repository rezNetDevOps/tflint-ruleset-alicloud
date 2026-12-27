package rules

import (
	"slices"
	"testing"

	"github.com/hashicorp/hcl/v2"
	"github.com/terraform-linters/tflint-plugin-sdk/helper"
	"github.com/zclconf/go-cty/cty"
)

func Test_AlicloudResourceMissingTags(t *testing.T) {
	const config = `
rule "alicloud_resource_missing_tags" {
  enabled = true
  tags    = ["Owner", "Env"]
}`

	issue := func(message string, start, end hcl.Pos) helper.Issues {
		return helper.Issues{
			{
				Rule:    NewAlicloudResourceMissingTagsRule(),
				Message: message,
				Range:   hcl.Range{Filename: "resource.tf", Start: start, End: end},
			},
		}
	}

	cases := []struct {
		Name     string
		Content  string
		Config   string
		Expected helper.Issues
	}{
		{
			Name: "no tags argument",
			Content: `
resource "alicloud_vpc" "main" {
  vpc_name = "main"
}`,
			Config:   config,
			Expected: issue(`alicloud_vpc.main is missing required tags: "Owner", "Env"`, hcl.Pos{Line: 2, Column: 1}, hcl.Pos{Line: 2, Column: 31}),
		},
		{
			Name: "one tag missing",
			Content: `
resource "alicloud_vpc" "main" {
  tags = { Env = "prod" }
}`,
			Config:   config,
			Expected: issue(`alicloud_vpc.main is missing required tags: "Owner"`, hcl.Pos{Line: 3, Column: 10}, hcl.Pos{Line: 3, Column: 26}),
		},
		{
			Name: "keys are case-sensitive",
			Content: `
resource "alicloud_vpc" "main" {
  tags = { Env = "prod", owner = "net" }
}`,
			Config:   config,
			Expected: issue(`alicloud_vpc.main is missing required tags: "Owner"`, hcl.Pos{Line: 3, Column: 10}, hcl.Pos{Line: 3, Column: 41}),
		},
		{
			Name: "null tags",
			Content: `
resource "alicloud_vpc" "main" {
  tags = null
}`,
			Config:   config,
			Expected: issue(`alicloud_vpc.main is missing required tags: "Owner", "Env"`, hcl.Pos{Line: 3, Column: 10}, hcl.Pos{Line: 3, Column: 14}),
		},
		{
			Name: "all tags present",
			Content: `
resource "alicloud_vpc" "main" {
  tags = {
    Env     = "prod"
    Owner   = "net"
    Project = "core"
  }
}`,
			Config:   config,
			Expected: helper.Issues{},
		},
		{
			Name: "tags from a variable default",
			Content: `
variable "tags" {
  type    = map(string)
  default = { Env = "prod", Owner = "net" }
}

resource "alicloud_vpc" "main" {
  tags = var.tags
}`,
			Config:   config,
			Expected: helper.Issues{},
		},
		{
			Name: "excluded resource type",
			Content: `
resource "alicloud_vpc" "main" {
  vpc_name = "main"
}`,
			Config: `
rule "alicloud_resource_missing_tags" {
  enabled = true
  tags    = ["Owner", "Env"]
  exclude = ["alicloud_vpc"]
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "resource type without tags support",
			Content: `
resource "alicloud_ram_group" "main" {
  name = "main"
}`,
			Config:   config,
			Expected: helper.Issues{},
		},
		{
			Name: "no rule configuration",
			Content: `
resource "alicloud_vpc" "main" {
  vpc_name = "main"
}`,
			Expected: helper.Issues{},
		},
	}

	rule := NewAlicloudResourceMissingTagsRule()

	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			files := map[string]string{"resource.tf": tc.Content}
			if tc.Config != "" {
				files[".tflint.hcl"] = tc.Config
			}
			runner := helper.TestRunner(t, files)

			if err := rule.Check(runner); err != nil {
				t.Fatalf("Unexpected error occurred: %s", err)
			}

			helper.AssertIssues(t, tc.Expected, runner.Issues)
		})
	}
}

func Test_tagKeys(t *testing.T) {
	cases := []struct {
		Name  string
		Tags  cty.Value
		Keys  []string
		Known bool
	}{
		{
			Name: "unknown map",
			Tags: cty.UnknownVal(cty.Map(cty.String)),
		},
		{
			Name: "sensitive map",
			Tags: cty.MapVal(map[string]cty.Value{"Env": cty.StringVal("prod")}).Mark("sensitive"),
		},
		{
			Name:  "null map",
			Tags:  cty.NullVal(cty.Map(cty.String)),
			Known: true,
		},
		{
			Name:  "unknown tag value",
			Tags:  cty.ObjectVal(map[string]cty.Value{"Env": cty.UnknownVal(cty.String)}),
			Keys:  []string{"Env"},
			Known: true,
		},
		{
			Name:  "sensitive tag value",
			Tags:  cty.ObjectVal(map[string]cty.Value{"Env": cty.StringVal("prod").Mark("sensitive")}),
			Keys:  []string{"Env"},
			Known: true,
		},
		{
			Name: "not a map",
			Tags: cty.StringVal("Env"),
		},
	}

	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			keys, known := tagKeys(tc.Tags)
			if known != tc.Known || !slices.Equal(keys, tc.Keys) {
				t.Fatalf("got %v, %t; want %v, %t", keys, known, tc.Keys, tc.Known)
			}
		})
	}
}
