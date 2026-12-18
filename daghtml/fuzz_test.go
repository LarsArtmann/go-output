package daghtml

import (
	"encoding/json/v2"
	"testing"
)

func FuzzDagToJSON(f *testing.F) {
	seeds := []struct {
		id, label, from, to string
	}{
		{"", "", "", ""},
		{"a", "a", "a", "a"},
		{"</script>", "<img src=x onerror=alert(1)>", "</script>", "</script>"},
		{"u2028", "line\u2028sep", "u2028", "u2028"},
		{"nul", "\x00byte", "nul", "nul"},
		{"emoji\U0001F680", "\U0001F680 fire", "emoji\U0001F680", "\u65e5\u672c\u8a9e"},
		{"&<>'\"", "&<>'\"", "&<>'\"", "&<>'\""},
	}

	for _, seed := range seeds {
		f.Add(seed.id, seed.label, seed.from, seed.to)
	}

	// The fuzzed strings flow into node IDs/labels and edge endpoints —
	// the same positions attacker-controlled data reaches in production.
	f.Fuzz(func(t *testing.T, id, label, from, to string) {
		dag := DAG{
			Nodes: []Node{
				{ID: id, Label: label},
				{ID: label, Label: id},
			},
			Edges: []Edge{{From: from, To: to, Label: label}},
		}

		out, err := dagToJSON(dag)
		if err != nil {
			// The encoder rejects invalid UTF-8 - a documented rejection
			// path (ADR 013: the caller gets a wrapped error), not a fuzz
			// failure. The checks below only apply to successful encodings.
			t.Skipf("encoder rejected the input (documented path): %v", err)
		}

		// The output must never contain a raw "<" (script-tag breakout) —
		// EscapeForHTML rewrites them as \u003c.
		if containsRawLt(out) {
			t.Fatalf("output contains a raw '<': %s", truncate(out, 200))
		}

		var decoded DAG
		if err := json.Unmarshal([]byte(out), &decoded); err != nil {
			t.Fatalf("output does not round-trip: %v", err)
		}

		if len(decoded.Nodes) != 2 || len(decoded.Edges) != 1 {
			t.Fatalf("round-trip lost data: %d nodes, %d edges", len(decoded.Nodes), len(decoded.Edges))
		}
	})
}

// containsRawLt reports whether s contains "<" outside JSON string escapes.
// EscapeForHTML guarantees none, so a plain scan is the assertion.
func containsRawLt(s string) bool {
	for i := range len(s) {
		if s[i] == '<' {
			return true
		}
	}

	return false
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}

	return s[:n] + "…"
}
