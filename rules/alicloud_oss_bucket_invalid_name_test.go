package rules

import (
	"testing"

	"github.com/hashicorp/hcl/v2"
	"github.com/terraform-linters/tflint-plugin-sdk/helper"
)

func Test_AlicloudOssBucketInvalidName(t *testing.T) {
	const expected = "expected 3-63 lowercase letters, digits or hyphens, starting and ending with a letter or digit"

	issue := func(name string, line, start, end int) helper.Issues {
		return helper.Issues{
			{
				Rule:    NewAlicloudOssBucketInvalidNameRule(),
				Message: `"` + name + `" is an invalid bucket name, ` + expected,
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
resource "alicloud_oss_bucket" "logs" {
  bucket = "My-Bucket"
}`,
			Expected: issue("My-Bucket", 3, 12, 23),
		},
		{
			Name: "underscore",
			Content: `
resource "alicloud_oss_bucket" "logs" {
  bucket = "my_bucket"
}`,
			Expected: issue("my_bucket", 3, 12, 23),
		},
		{
			Name: "dot",
			Content: `
resource "alicloud_oss_bucket" "logs" {
  bucket = "my.bucket"
}`,
			Expected: issue("my.bucket", 3, 12, 23),
		},
		{
			Name: "leading hyphen",
			Content: `
resource "alicloud_oss_bucket" "logs" {
  bucket = "-logs"
}`,
			Expected: issue("-logs", 3, 12, 19),
		},
		{
			Name: "trailing hyphen",
			Content: `
resource "alicloud_oss_bucket" "logs" {
  bucket = "logs-"
}`,
			Expected: issue("logs-", 3, 12, 19),
		},
		{
			Name: "too short",
			Content: `
resource "alicloud_oss_bucket" "logs" {
  bucket = "ab"
}`,
			Expected: issue("ab", 3, 12, 16),
		},
		{
			Name: "valid names",
			Content: `
resource "alicloud_oss_bucket" "a" {
  bucket = "abc"
}

resource "alicloud_oss_bucket" "b" {
  bucket = "examplebucket-2024"
}

resource "alicloud_oss_bucket" "c" {
  bucket = "123-logs-cn-hangzhou"
}

resource "alicloud_oss_bucket" "d" {
  bucket = "abcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghij123"
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "variable with default",
			Content: `
variable "bucket_name" {
  type    = string
  default = "Logs"
}

resource "alicloud_oss_bucket" "logs" {
  bucket = var.bucket_name
}`,
			Expected: issue("Logs", 8, 12, 27),
		},
		{
			Name: "bucket not set",
			Content: `
resource "alicloud_oss_bucket" "logs" {
  acl = "private"
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "empty variable default",
			Content: `
variable "bucket_name" {
  type    = string
  default = ""
}

resource "alicloud_oss_bucket" "test" {
  bucket = var.bucket_name
}`,
			Expected: helper.Issues{},
		},
	}

	rule := NewAlicloudOssBucketInvalidNameRule()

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
