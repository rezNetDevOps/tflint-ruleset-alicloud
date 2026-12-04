package rules

import (
	"fmt"
	"strings"
	"testing"

	"github.com/hashicorp/hcl/v2"
	"github.com/terraform-linters/tflint-plugin-sdk/helper"
)

func ramPolicyOfLength(length int, pad string) string {
	const prefix = `{"Version":"1","Statement":[{"Effect":"Allow","Action":"oss:GetObject","Resource":"acs:oss:*:*:`
	const suffix = `"}]}`
	return prefix + strings.Repeat(pad, length-len(prefix)-len(suffix)) + suffix
}

func Test_AlicloudRAMPolicyTooLong(t *testing.T) {
	heredoc := func(attribute, document string) string {
		return fmt.Sprintf(`
resource "alicloud_ram_policy" "app" {
  policy_name = "app"
  %s = <<EOT
%s
EOT
}`, attribute, document)
	}

	issue := func(attribute string, length, start int) helper.Issues {
		return helper.Issues{
			{
				Rule:    NewAlicloudRAMPolicyTooLongRule(),
				Message: fmt.Sprintf("%s is %d characters long without whitespace, the limit is 6144", attribute, length),
				Range: hcl.Range{
					Filename: "resource.tf",
					Start:    hcl.Pos{Line: 4, Column: start},
					End:      hcl.Pos{Line: 6, Column: 4},
				},
			},
		}
	}

	atLimit := ramPolicyOfLength(6144, "a")
	pretty := strings.Replace(atLimit, `"Statement":`, "\n  \"Statement\": ", 1)
	pretty = strings.ReplaceAll(pretty, ",", ",\n    "+strings.Repeat(" ", 20))

	cases := []struct {
		Name     string
		Content  string
		Expected helper.Issues
	}{
		{
			Name:     "over the limit",
			Content:  heredoc("policy_document", ramPolicyOfLength(6145, "a")),
			Expected: issue("policy_document", 6145, 21),
		},
		{
			Name:     "at the limit",
			Content:  heredoc("policy_document", atLimit),
			Expected: helper.Issues{},
		},
		{
			Name:     "over the limit only with whitespace",
			Content:  heredoc("policy_document", pretty),
			Expected: helper.Issues{},
		},
		{
			Name:     "multibyte characters counted once",
			Content:  heredoc("policy_document", atLimit[:100]+strings.Repeat("é", 10)+atLimit[110:]),
			Expected: helper.Issues{},
		},
		{
			Name:     "deprecated document attribute",
			Content:  heredoc("document", ramPolicyOfLength(7000, "a")),
			Expected: issue("document", 7000, 14),
		},
		{
			Name:     "invalid JSON",
			Content:  heredoc("policy_document", strings.Repeat("a", 7000)),
			Expected: helper.Issues{},
		},
		{
			Name: "other resource",
			Content: fmt.Sprintf(`
resource "alicloud_ram_role" "app" {
  document = <<EOT
%s
EOT
}`, ramPolicyOfLength(7000, "a")),
			Expected: helper.Issues{},
		},
	}

	rule := NewAlicloudRAMPolicyTooLongRule()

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
