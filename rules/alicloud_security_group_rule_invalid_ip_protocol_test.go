package rules

import (
	"testing"

	"github.com/hashicorp/hcl/v2"
	"github.com/terraform-linters/tflint-plugin-sdk/helper"
)

func Test_AlicloudSecurityGroupRuleInvalidIPProtocol(t *testing.T) {
	issue := func(protocol string, line, start, end int) helper.Issues {
		return helper.Issues{
			{
				Rule:    NewAlicloudSecurityGroupRuleInvalidIPProtocolRule(),
				Message: `"` + protocol + `" is an invalid IP protocol, expected one of tcp, udp, icmp, icmpv6, gre, all`,
				Range: hcl.Range{
					Filename: "resource.tf",
					Start:    hcl.Pos{Line: line, Column: start},
					End:      hcl.Pos{Line: line, Column: end},
				},
			},
		}
	}

	cases := []struct {
		Name     string
		Content  string
		Expected helper.Issues
	}{
		{
			Name: "uppercase",
			Content: `
resource "alicloud_security_group_rule" "ssh" {
  ip_protocol = "TCP"
}`,
			Expected: issue("TCP", 3, 17, 22),
		},
		{
			Name: "protocol number",
			Content: `
resource "alicloud_security_group_rule" "ssh" {
  ip_protocol = "6"
}`,
			Expected: issue("6", 3, 17, 20),
		},
		{
			Name: "unknown protocol",
			Content: `
resource "alicloud_security_group_rule" "ssh" {
  ip_protocol = "http"
}`,
			Expected: issue("http", 3, 17, 23),
		},
		{
			Name: "valid protocols",
			Content: `
resource "alicloud_security_group_rule" "a" {
  ip_protocol = "tcp"
}

resource "alicloud_security_group_rule" "b" {
  ip_protocol = "udp"
}

resource "alicloud_security_group_rule" "c" {
  ip_protocol = "icmp"
}

resource "alicloud_security_group_rule" "d" {
  ip_protocol = "icmpv6"
}

resource "alicloud_security_group_rule" "e" {
  ip_protocol = "gre"
}

resource "alicloud_security_group_rule" "f" {
  ip_protocol = "all"
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "variable with default",
			Content: `
variable "protocol" {
  type    = string
  default = "Tcp"
}

resource "alicloud_security_group_rule" "ssh" {
  ip_protocol = var.protocol
}`,
			Expected: issue("Tcp", 8, 17, 29),
		},
		{
			Name: "ip_protocol not set",
			Content: `
resource "alicloud_security_group_rule" "ssh" {
  type = "ingress"
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "empty variable default",
			Content: `
variable "ip_protocol" {
  type    = string
  default = ""
}

resource "alicloud_security_group_rule" "test" {
  type              = "ingress"
  security_group_id = "sg-example"
  ip_protocol = var.ip_protocol
}`,
			Expected: helper.Issues{},
		},
	}

	rule := NewAlicloudSecurityGroupRuleInvalidIPProtocolRule()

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
