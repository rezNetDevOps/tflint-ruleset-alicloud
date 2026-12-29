package rules

import (
	"fmt"

	"github.com/rezNetDevOps/tflint-ruleset-alicloud/project"
	"github.com/terraform-linters/tflint-plugin-sdk/hclext"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
)

// AlicloudSlbLoadBalancerDeprecatedRule checks that Classic Load Balancer resources are not used.
type AlicloudSlbLoadBalancerDeprecatedRule struct {
	tflint.DefaultRule

	resourceTypes []string
}

// NewAlicloudSlbLoadBalancerDeprecatedRule returns a new rule.
func NewAlicloudSlbLoadBalancerDeprecatedRule() *AlicloudSlbLoadBalancerDeprecatedRule {
	return &AlicloudSlbLoadBalancerDeprecatedRule{
		// alicloud_slb is the name the resource had before provider version 1.123.1.
		resourceTypes: []string{"alicloud_slb", "alicloud_slb_load_balancer"},
	}
}

// Name returns the rule name.
func (r *AlicloudSlbLoadBalancerDeprecatedRule) Name() string {
	return "alicloud_slb_load_balancer_deprecated"
}

// Enabled returns whether the rule is enabled by default.
func (r *AlicloudSlbLoadBalancerDeprecatedRule) Enabled() bool {
	return false
}

// Severity returns the rule severity.
func (r *AlicloudSlbLoadBalancerDeprecatedRule) Severity() tflint.Severity {
	return tflint.NOTICE
}

// Link returns the rule reference link.
func (r *AlicloudSlbLoadBalancerDeprecatedRule) Link() string {
	return project.ReferenceLink(r.Name())
}

// Check reports every Classic Load Balancer resource.
func (r *AlicloudSlbLoadBalancerDeprecatedRule) Check(runner tflint.Runner) error {
	for _, resourceType := range r.resourceTypes {
		resources, err := runner.GetResourceContent(resourceType, &hclext.BodySchema{}, nil)
		if err != nil {
			return err
		}

		for _, resource := range resources.Blocks {
			if err := runner.EmitIssue(
				r,
				fmt.Sprintf("%q creates a previous generation Classic Load Balancer, use an Application Load Balancer (ALB) or Network Load Balancer (NLB)", resourceType),
				resource.DefRange,
			); err != nil {
				return err
			}
		}
	}

	return nil
}
