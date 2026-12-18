package daghtml

import (
	"os"
	"os/exec"
	"testing"
)

// TestGraphJS runs the embedded layout engine's own test suite
// (jstest/graph.test.mjs) under Node when a runner is present. CI installs
// Node, so the JS tests gate there too; a host without Node skips instead
// of failing — the Go golden files still pin the rendered markup.
func TestGraphJS(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not in PATH: skipping the embedded-JS suite")
	}

	if _, err := os.Stat("jstest/harness.mjs"); err != nil {
		t.Fatalf("jstest/harness.mjs missing: %v", err)
	}

	args := []string{"--test", "jstest/graph.test.mjs", "jstest/feature.test.mjs", "jstest/bench.test.mjs"}
	cmd := exec.CommandContext(t.Context(), node, args...)

	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("the embedded-JS suite failed under %s:\n%s", node, out)
	}
}
