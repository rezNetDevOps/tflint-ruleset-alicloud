package rules

import (
	"fmt"
	"regexp"

	"github.com/rezNetDevOps/tflint-ruleset-alicloud/project"
	"github.com/terraform-linters/tflint-plugin-sdk/hclext"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
)

var ossBucketName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,61}[a-z0-9]$`)

// AlicloudOssBucketInvalidNameRule checks that bucket follows the OSS bucket naming rules.
type AlicloudOssBucketInvalidNameRule struct {
	tflint.DefaultRule

	resourceType  string
	attributeName string
}

// NewAlicloudOssBucketInvalidNameRule returns a new rule.
func NewAlicloudOssBucketInvalidNameRule() *AlicloudOssBucketInvalidNameRule {
	return &AlicloudOssBucketInvalidNameRule{
		resourceType:  "alicloud_oss_bucket",
		attributeName: "bucket",
	}
}

// Name returns the rule name.
func (r *AlicloudOssBucketInvalidNameRule) Name() string {
	return "alicloud_oss_bucket_invalid_name"
}

// Enabled returns whether the rule is enabled by default.
func (r *AlicloudOssBucketInvalidNameRule) Enabled() bool {
	return true
}

// Severity returns the rule severity.
func (r *AlicloudOssBucketInvalidNameRule) Severity() tflint.Severity {
	return tflint.ERROR
}

// Link returns the rule reference link.
func (r *AlicloudOssBucketInvalidNameRule) Link() string {
	return project.ReferenceLink(r.Name())
}

// Check reports bucket names that OSS would reject.
func (r *AlicloudOssBucketInvalidNameRule) Check(runner tflint.Runner) error {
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

		err := runner.EvaluateExpr(attribute.Expr, func(name string) error {
			// Modules use "" as the default of a variable the caller must set.
			if name == "" || ossBucketName.MatchString(name) {
				return nil
			}
			return runner.EmitIssue(
				r,
				fmt.Sprintf("%q is an invalid bucket name, expected 3-63 lowercase letters, digits or hyphens, starting and ending with a letter or digit", name),
				attribute.Expr.Range(),
			)
		}, nil)
		if err != nil {
			return err
		}
	}

	return nil
}
