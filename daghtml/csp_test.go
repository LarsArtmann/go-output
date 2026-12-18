package daghtml

import (
	"strings"
	"testing"
)

func TestRender_NonceCSP(t *testing.T) {
	t.Parallel()

	out, err := Render(sampleDAG(), WithNonce("abc123"))
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	if !strings.Contains(out, `nonce="abc123"`) {
		t.Error("expected nonce attributes on style/script elements")
	}

	if strings.Contains(out, "'unsafe-inline'") {
		t.Error("nonce CSP must not allow unsafe-inline")
	}

	if !strings.Contains(out, "'nonce-abc123'") {
		t.Error("expected the CSP meta to allow the nonce")
	}

	// The style element and both executable scripts carry the nonce.
	if got := strings.Count(out, `nonce="abc123"`); got != 3 {
		t.Errorf("want the nonce on the style and both executable scripts, found %d nonce attributes", got)
	}

	section, err := GraphHTML(sampleDAG(), WithNonce("abc123"))
	if err != nil {
		t.Fatalf("GraphHTML failed: %v", err)
	}

	// The JSON data block does not execute and carries no nonce, so a
	// nonce-policy host page sees exactly the two executable scripts marked.
	if got := strings.Count(section, `nonce="abc123"`); got != 2 {
		t.Errorf("GraphHTML: want the nonce on both executable scripts, found %d nonce attributes", got)
	}

	if !strings.Contains(section, `initDAGGraph("dag-container", "dag-data"`) {
		t.Error("GraphHTML: expected the init call to survive the nonce variant")
	}

	plain, err := Render(sampleDAG())
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	if strings.Contains(plain, "nonce=") {
		t.Error("default render must carry no nonce attributes")
	}
}

func TestValidCSPNonce(t *testing.T) {
	t.Parallel()

	tests := []struct {
		nonce string
		valid bool
	}{
		{"abc123", true},
		{"dmFsaSBub25jZQ==", true},
		{"a-b_c/d+e=", true},
		{"A", true},
		{"", false},
		{"=", false},
		{"a===", false},
		{"a=b", false},
		{"ab c", false},
		{"ab'c", false},
		{"ab\"c", false},
		{"\u00e4bc", false},
	}

	for _, tt := range tests {
		if got := validCSPNonce(tt.nonce); got != tt.valid {
			t.Errorf("validCSPNonce(%q) = %v, want %v", tt.nonce, got, tt.valid)
		}
	}
}

func TestRender_ScriptSrc(t *testing.T) {
	t.Parallel()

	out, err := Render(sampleDAG(), WithScriptSrc("/static/dag.js"))
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	if !strings.Contains(out, `<script src="/static/dag.js"></script>`) {
		t.Error("expected a reference to the external library script")
	}

	// The library defines initDAGGraph once and the init call names it once:
	// a count of one proves the library body is no longer inlined.
	if got := strings.Count(out, "initDAGGraph"); got != 1 {
		t.Errorf("want only the init call to mention initDAGGraph, found %d", got)
	}

	if !strings.Contains(out, `<script type="application/json" id="dag-data">`) {
		t.Error("expected the graph section to keep owning the JSON data block")
	}

	// An external script is not covered by 'unsafe-inline': the page policy
	// must allow the same origin for the reference to load.
	if !strings.Contains(out, "script-src 'unsafe-inline' 'self';") {
		t.Error("expected the page policy to allow the same-origin script reference")
	}

	section, err := GraphHTML(sampleDAG(), WithScriptSrc("/static/dag.js"), WithNonce("n1"))
	if err != nil {
		t.Fatalf("GraphHTML failed: %v", err)
	}

	if !strings.Contains(section, `<script src="/static/dag.js" nonce="n1"></script>`) {
		t.Errorf("expected the script reference to carry the nonce:\n%s", section)
	}

	if !strings.Contains(section, `<script nonce="n1">initDAGGraph(`) {
		t.Errorf("expected the init call to carry the nonce:\n%s", section)
	}

	hijack, err := GraphHTML(sampleDAG(), WithScriptSrc("javascript:alert(1)"))
	if err != nil {
		t.Fatalf("GraphHTML failed: %v", err)
	}

	if strings.Contains(hijack, "javascript:") {
		t.Error("a script URL with an executable scheme must be neutralized")
	}

	inline, err := Render(sampleDAG())
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	if strings.Contains(inline, "<script src=") || strings.Contains(inline, "'self'") {
		t.Error("default render must stay self-contained")
	}
}
