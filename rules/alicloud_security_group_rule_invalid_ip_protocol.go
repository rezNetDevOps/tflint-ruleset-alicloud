package rules

import (
	"fmt"
	"slices"
	"strings"

	"github.com/rezNetDevOps/tflint-ruleset-alicloud/project"
	"github.com/terraform-linters/tflint-plugin-sdk/hclext"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
)

var securityGroupRuleIPProtocols = []string{"tcp", "udp", "icmp", "icmpv6", "gre", "all"}

// AlicloudSecurityGroupRuleInvalidIPProtocolRule checks that ip_protocol is one the provider accepts.
type AlicloudSecurityGroupRuleInvalidIPProtocolRule struct {
	tflint.DefaultRule

	resourceType  string
	attributeName string
}

// NewAlicloudSecurityGroupRuleInvalidIPProtocolRule returns a new rule.
func NewAlicloudSecurityGroupRuleInvalidIPProtocolRule() *AlicloudSecurityGroupRuleInvalidIPProtocolRule {
	return &AlicloudSecurityGroupRuleInvalidIPProtocolRule{
		resourceType:  "alicloud_security_group_rule",
		attributeName: "ip_protocol",
	}
}

// Name returns the rule name.
func (r *AlicloudSecurityGroupRuleInvalidIPProtocolRule) Name() string {
	return "alicloud_security_group_rule_invalid_ip_protocol"
}

// Enabled returns whether the rule is enabled by default.
func (r *AlicloudSecurityGroupRuleInvalidIPProtocolRule) Enabled() bool {
	return true
}

// Severity returns the rule severity.
func (r *AlicloudSecurityGroupRuleInvalidIPProtocolRule) Severity() tflint.Severity {
	return tflint.ERROR
}

// Link returns the rule reference link.
func (r *AlicloudSecurityGroupRuleInvalidIPProtocolRule) Link() string {
	return project.ReferenceLink(r.Name())
}

// Check reports ip_protocol values that are not in the provider's list.
func (r *AlicloudSecurityGroupRuleInvalidIPProtocolRule) Check(runner tflint.Runner) error {
	resources, err := runner.GetResourceContent(r.resourceType, &hclext.BodySchema{
		Attributes: []hclext.AttributeSchema{{Name: r.attributeName}},
	}, nil)
	if err != nil {
		return err
	}

	for _, resource := range resources.Blocks {
		attribute, exists := resource.Body.Attributes[r.attributeName]
		if !exists {
			continue
		}

		err := runner.EvaluateExpr(attribute.Expr, func(protocol string) error {
			// Modules use "" as the default of a variable the caller must set.
			if protocol == "" || slices.Contains(securityGroupRuleIPProtocols, protocol) {
				return nil
			}
			return runner.EmitIssue(
				r,
				fmt.Sprintf("%q is an invalid IP protocol, expected one of %s", protocol, strings.Join(securityGroupRuleIPProtocols, ", ")),
				attribute.Expr.Range(),
			)
		}, nil)
		if err != nil {
			return err
		}
	}

	return nil
}
