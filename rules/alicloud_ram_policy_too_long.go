package rules

import (
	"bytes"
	"encoding/json"
	"fmt"
	"unicode/utf8"

	"github.com/rezNetDevOps/tflint-ruleset-alicloud/project"
	"github.com/terraform-linters/tflint-plugin-sdk/hclext"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
)

const ramPolicyMaxLength = 6144

// AlicloudRAMPolicyTooLongRule checks that a custom RAM policy document fits the RAM size limit.
type AlicloudRAMPolicyTooLongRule struct {
	tflint.DefaultRule

	resourceType   string
	attributeNames []string
}

// NewAlicloudRAMPolicyTooLongRule returns a new rule.
func NewAlicloudRAMPolicyTooLongRule() *AlicloudRAMPolicyTooLongRule {
	return &AlicloudRAMPolicyTooLongRule{
		resourceType:   "alicloud_ram_policy",
		attributeNames: []string{"policy_document", "document"},
	}
}

// Name returns the rule name.
func (r *AlicloudRAMPolicyTooLongRule) Name() string {
	return "alicloud_ram_policy_too_long"
}

// Enabled returns whether the rule is enabled by default.
func (r *AlicloudRAMPolicyTooLongRule) Enabled() bool {
	return true
}

// Severity returns the rule severity.
func (r *AlicloudRAMPolicyTooLongRule) Severity() tflint.Severity {
	return tflint.ERROR
}

// Link returns the rule reference link.
func (r *AlicloudRAMPolicyTooLongRule) Link() string {
	return project.ReferenceLink(r.Name())
}

// Check reports policy documents longer than the RAM limit once whitespace is removed.
func (r *AlicloudRAMPolicyTooLongRule) Check(runner tflint.Runner) error {
	schema := &hclext.BodySchema{}
	for _, name := range r.attributeNames {
		schema.Attributes = append(schema.Attributes, hclext.AttributeSchema{Name: name})
	}

	resources, err := runner.GetResourceContent(r.resourceType, schema, nil)
	if err != nil {
		return err
	}

	for _, resource := range resources.Blocks {
		for _, name := range r.attributeNames {
			attribute, exists := resource.Body.Attributes[name]
			if !exists {
				continue
			}

			err := runner.EvaluateExpr(attribute.Expr, func(document string) error {
				var compact bytes.Buffer
				if err := json.Compact(&compact, []byte(document)); err != nil {
					return nil
				}
				length := utf8.RuneCount(compact.Bytes())
				if length <= ramPolicyMaxLength {
					return nil
				}
				return runner.EmitIssue(
					r,
					fmt.Sprintf("%s is %d characters long without whitespace, the limit is %d", name, length, ramPolicyMaxLength),
					attribute.Expr.Range(),
				)
			}, nil)
			if err != nil {
				return err
			}
		}
	}

	return nil
}
