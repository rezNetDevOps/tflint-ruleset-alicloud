package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/rezNetDevOps/tflint-ruleset-alicloud/project"
)

type result struct {
	Issues []issue `json:"issues"`
	Errors []any   `json:"errors"`
}

// TFLint v0.59.1 added "fixed" and "fixable". They are left out here so that
// the same result.json works with older versions.
type issue struct {
	Rule    any `json:"rule"`
	Message any `json:"message"`
	Range   any `json:"range"`
	Callers any `json:"callers"`
}

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

func run(m *testing.M) int {
	if _, err := exec.LookPath("tflint"); err != nil {
		fmt.Fprintln(os.Stderr, "tflint is required to run the integration tests:", err)
		return 1
	}

	pluginDir, err := os.MkdirTemp("", "tflint-ruleset-alicloud")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer os.RemoveAll(pluginDir)

	plugin := filepath.Join(pluginDir, "tflint-ruleset-alicloud")
	if runtime.GOOS == "windows" {
		plugin += ".exe"
	}
	if out, err := exec.Command("go", "build", "-o", plugin, "..").CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "failed to build the plugin: %s\n%s", err, out)
		return 1
	}

	if err := os.Setenv("TFLINT_PLUGIN_DIR", pluginDir); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return m.Run()
}

func TestIntegration(t *testing.T) {
	cases := []struct {
		Name string
		Dir  string
	}{
		{Name: "default rules", Dir: "basic"},
		{Name: "enabled and configured rules", Dir: "rule-config"},
		{Name: "values not known before apply", Dir: "unknown-values"},
	}

	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()

			var stdout, stderr bytes.Buffer
			cmd := exec.Command("tflint", "--format", "json", "--force")
			cmd.Dir = tc.Dir
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr
			if err := cmd.Run(); err != nil {
				t.Fatalf("%s, stdout=%s stderr=%s", err, stdout.String(), stderr.String())
			}

			rawWant, err := os.ReadFile(filepath.Join(tc.Dir, "result.json"))
			if err != nil {
				t.Fatal(err)
			}
			rawWant = bytes.ReplaceAll(rawWant, []byte("{{version}}"), []byte(project.Version))

			var want, got result
			if err := json.Unmarshal(rawWant, &want); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
				t.Fatalf("%s, stdout=%s", err, stdout.String())
			}

			if diff := cmp.Diff(want, got); diff != "" {
				t.Fatalf("result mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
