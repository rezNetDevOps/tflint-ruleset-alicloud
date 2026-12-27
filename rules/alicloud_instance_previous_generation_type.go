package rules

import (
	"fmt"
	"slices"
	"strings"

	"github.com/rezNetDevOps/tflint-ruleset-alicloud/project"
	"github.com/terraform-linters/tflint-plugin-sdk/hclext"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
)

// The first group is retired, the second is listed as not recommended:
// https://www.alibabacloud.com/help/en/ecs/user-guide/retired-instance-types
// https://www.alibabacloud.com/help/en/ecs/user-guide/overview-of-instance-families
var previousGenerationInstanceFamilies = []string{
	"c1", "c2", "c4", "ce4", "cm4", "d1", "e3", "ebmc4", "ebmgn6ia", "ebmhfg5",
	"ebmre6-6t", "g5se", "ga1", "gn4", "gn5", "gn5i", "i1", "m1", "m2", "n1",
	"n2", "re4", "re4e", "re6", "s1", "s2", "s3", "sccg5", "sccgn6", "sccgn6e",
	"sccgn6ne", "scch5", "scchfc6", "scchfg6", "scchfr6", "sn1", "sn2", "t1",
	"vgn5i", "vgn6i-m4", "vgn6i-m8",

	"c5", "d1ne", "e4", "ebmc5s", "ebmg5", "ebmg5s", "ebmr5s", "g5", "hfc5",
	"hfg5", "ic5", "mn4", "n4", "r5", "se1", "se1ne", "sn1ne", "sn2ne", "t5",
	"v5", "xn4",
}

// AlicloudInstancePreviousGenerationTypeRule checks that instance_type is not of a previous generation.
type AlicloudInstancePreviousGenerationTypeRule struct {
	tflint.DefaultRule

	resourceType  string
	attributeName string
}

// NewAlicloudInstancePreviousGenerationTypeRule returns a new rule.
func NewAlicloudInstancePreviousGenerationTypeRule() *AlicloudInstancePreviousGenerationTypeRule {
	return &AlicloudInstancePreviousGenerationTypeRule{
		resourceType:  "alicloud_instance",
		attributeName: "instance_type",
	}
}

// Name returns the rule name.
func (r *AlicloudInstancePreviousGenerationTypeRule) Name() string {
	return "alicloud_instance_previous_generation_type"
}

// Enabled returns whether the rule is enabled by default.
func (r *AlicloudInstancePreviousGenerationTypeRule) Enabled() bool {
	return false
}

// Severity returns the rule severity.
func (r *AlicloudInstancePreviousGenerationTypeRule) Severity() tflint.Severity {
	return tflint.WARNING
}

// Link returns the rule reference link.
func (r *AlicloudInstancePreviousGenerationTypeRule) Link() string {
	return project.ReferenceLink(r.Name())
}

// Check reports instance_type values that belong to a previous generation instance family.
func (r *AlicloudInstancePreviousGenerationTypeRule) Check(runner tflint.Runner) error {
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

		err := runner.EvaluateExpr(attribute.Expr, func(instanceType string) error {
			if !isPreviousGeneration(instanceType) {
				return nil
			}
			return runner.EmitIssue(
				r,
				fmt.Sprintf("%q is a previous generation instance type, use a current instance family", instanceType),
				attribute.Expr.Range(),
			)
		}, nil)
		if err != nil {
			return err
		}
	}

	return nil
}

// isPreviousGeneration matches the family with and without its ratio suffix, so
// gn5 covers gn5-c4g1, while vgn6i-m4 does not cover vgn6i-m4-vws.
func isPreviousGeneration(instanceType string) bool {
	parts := strings.Split(instanceType, ".")
	if len(parts) != 3 || parts[0] != "ecs" {
		return false
	}
	base, _, _ := strings.Cut(parts[1], "-")
	return slices.Contains(previousGenerationInstanceFamilies, parts[1]) ||
		slices.Contains(previousGenerationInstanceFamilies, base)
}
