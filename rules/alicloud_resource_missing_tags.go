package rules

import (
	"fmt"
	"slices"
	"strings"

	"github.com/rezNetDevOps/tflint-ruleset-alicloud/project"
	"github.com/terraform-linters/tflint-plugin-sdk/hclext"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
	"github.com/zclconf/go-cty/cty"
)

// AlicloudResourceMissingTagsRule checks that resources have the tag keys required by the configuration.
type AlicloudResourceMissingTagsRule struct {
	tflint.DefaultRule

	attributeName string
}

type alicloudResourceMissingTagsRuleConfig struct {
	Tags    []string `hclext:"tags"`
	Exclude []string `hclext:"exclude,optional"`
}

// NewAlicloudResourceMissingTagsRule returns a new rule.
func NewAlicloudResourceMissingTagsRule() *AlicloudResourceMissingTagsRule {
	return &AlicloudResourceMissingTagsRule{
		attributeName: "tags",
	}
}

// Name returns the rule name.
func (r *AlicloudResourceMissingTagsRule) Name() string {
	return "alicloud_resource_missing_tags"
}

// Enabled returns whether the rule is enabled by default.
func (r *AlicloudResourceMissingTagsRule) Enabled() bool {
	return false
}

// Severity returns the rule severity.
func (r *AlicloudResourceMissingTagsRule) Severity() tflint.Severity {
	return tflint.NOTICE
}

// Link returns the rule reference link.
func (r *AlicloudResourceMissingTagsRule) Link() string {
	return project.ReferenceLink(r.Name())
}

// Check reports resources that support tags but lack a required tag key.
func (r *AlicloudResourceMissingTagsRule) Check(runner tflint.Runner) error {
	config := alicloudResourceMissingTagsRuleConfig{}
	if err := runner.DecodeRuleConfig(r.Name(), &config); err != nil {
		return err
	}
	if len(config.Tags) == 0 {
		return nil
	}

	for _, resourceType := range taggableResources {
		if slices.Contains(config.Exclude, resourceType) {
			continue
		}

		resources, err := runner.GetResourceContent(resourceType, &hclext.BodySchema{
			Attributes: []hclext.AttributeSchema{{Name: r.attributeName}},
		}, nil)
		if err != nil {
			return err
		}

		for _, resource := range resources.Blocks {
			var keys []string
			location := resource.DefRange

			if attribute, exists := resource.Body.Attributes[r.attributeName]; exists {
				known := false
				err := runner.EvaluateExpr(attribute.Expr, func(tags cty.Value) error {
					keys, known = tagKeys(tags)
					return nil
				}, nil)
				if err != nil {
					return err
				}
				if !known {
					continue
				}
				location = attribute.Expr.Range()
			}

			var missing []string
			for _, tag := range config.Tags {
				if !slices.Contains(keys, tag) {
					missing = append(missing, fmt.Sprintf("%q", tag))
				}
			}
			if len(missing) == 0 {
				continue
			}

			if err := runner.EmitIssue(
				r,
				fmt.Sprintf("%s.%s is missing required tags: %s", resource.Labels[0], resource.Labels[1], strings.Join(missing, ", ")),
				location,
			); err != nil {
				return err
			}
		}
	}

	return nil
}

// tagKeys returns the keys of a tags value, and false if any key could not be determined.
// Unknown and sensitive tag values do not matter because only the keys are checked.
func tagKeys(tags cty.Value) ([]string, bool) {
	if tags.IsMarked() || !tags.IsKnown() {
		return nil, false
	}
	if tags.IsNull() {
		return nil, true
	}
	if !tags.CanIterateElements() {
		return nil, false
	}

	var keys []string
	for it := tags.ElementIterator(); it.Next(); {
		key, _ := it.Element()
		if key.IsMarked() || !key.IsKnown() || key.IsNull() || !key.Type().Equals(cty.String) {
			return nil, false
		}
		keys = append(keys, key.AsString())
	}
	return keys, true
}
