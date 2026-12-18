package daghtml

import (
	"errors"
	"strings"
	"testing"
)

func TestValidate_Clean(t *testing.T) {
	t.Parallel()

	issues := sampleDAG().Validate()

	if len(issues) != 0 {
		t.Errorf("sampleDAG should validate clean, got %v", issues)
	}
}

func TestValidate_DuplicateNode(t *testing.T) {
	t.Parallel()

	dag := DAG{Nodes: []Node{{ID: "a", Label: "A"}, {ID: "a", Label: "A2"}}}
	issues := dag.Validate()

	if len(issues) != 1 || issues[0].Kind != "duplicate-node" || issues[0].Subject != "a" {
		t.Fatalf("expected one duplicate-node issue for a, got %v", issues)
	}
}

func TestValidate_UnknownEndpoint(t *testing.T) {
	t.Parallel()

	dag := DAG{
		Nodes: []Node{{ID: "a", Label: "A"}},
		Edges: []Edge{{From: "a", To: "ghost"}},
	}
	issues := dag.Validate()

	if len(issues) != 1 || issues[0].Kind != "unknown-endpoint" {
		t.Fatalf("expected one unknown-endpoint issue, got %v", issues)
	}

	if !strings.Contains(issues[0].Message, "ghost") {
		t.Errorf("issue message should name the missing endpoint, got %q", issues[0].Message)
	}
}

func TestValidate_SelfLoopAndDuplicateEdge(t *testing.T) {
	t.Parallel()

	dag := DAG{
		Nodes: []Node{{ID: "a", Label: "A"}, {ID: "b", Label: "B"}},
		Edges: []Edge{{From: "a", To: "a"}, {From: "a", To: "b"}, {From: "a", To: "b"}},
	}
	kinds := map[string]int{}

	for _, issue := range dag.Validate() {
		kinds[issue.Kind]++
	}

	if kinds["self-loop"] != 1 || kinds["duplicate-edge"] != 1 {
		t.Fatalf("expected one self-loop and one duplicate-edge, got %v", kinds)
	}
}

func TestIssue_StringFormat(t *testing.T) {
	t.Parallel()

	issue := Issue{Kind: "self-loop", Subject: "a->a", Message: "edge connects a node to itself"}
	if got := issue.String(); got != "self-loop: a->a — edge connects a node to itself" {
		t.Errorf("unexpected String(): %q", got)
	}
}

func TestRender_FindingsNotice(t *testing.T) {
	t.Parallel()

	dag := DAG{
		Nodes: []Node{{ID: "a", Label: "A"}},
		Edges: []Edge{{From: "a", To: "ghost"}},
	}

	out, err := Render(dag, WithFindingsNotice(true))
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	if !strings.Contains(out, `class="graph-findings"`) || !strings.Contains(out, "unknown-endpoint") {
		t.Error("expected the findings notice to surface the unknown-endpoint issue")
	}

	clean, err := Render(sampleDAG(), WithFindingsNotice(true))
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	if strings.Contains(clean, `class="graph-findings"`) {
		t.Error("clean DAG should render no findings notice")
	}
}

func TestRender_InvalidOptions(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		opts []Option
		want string
	}{
		{"zero height", []Option{WithHeight(0)}, "WithHeight"},
		{"negative height", []Option{WithHeight(-5)}, "WithHeight"},
		{"empty container", []Option{WithContainerID("")}, "WithContainerID"},
		{"empty data", []Option{WithDataID("")}, "WithDataID"},
		{"equal ids", []Option{WithContainerID("x"), WithDataID("x")}, "WithContainerID/WithDataID"},
		{"bad direction", []Option{WithDirection("diagonal")}, "WithDirection"},
		{"empty nonce", []Option{WithNonce("")}, "WithNonce"},
		{"nonce with a quote", []Option{WithNonce("ab'c")}, "WithNonce"},
		{"nonce over-padded", []Option{WithNonce("abc===")}, "WithNonce"},
		{"empty script src", []Option{WithScriptSrc("  ")}, "WithScriptSrc"},
	}

	for _, tc := range cases {
		_, err := Render(sampleDAG(), tc.opts...)
		if err == nil {
			t.Errorf("%s: expected an error", tc.name)
			continue
		}

		optErr, ok := errors.AsType[*InvalidOptionError](err)
		if !ok {
			t.Errorf("%s: expected *InvalidOptionError, got %T", tc.name, err)
		} else if !strings.Contains(optErr.Error(), tc.want) {
			t.Errorf("%s: error %q should name %q", tc.name, optErr.Error(), tc.want)
		}
	}
}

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

func TestRender_Legend(t *testing.T) {
	t.Parallel()

	out, err := Render(sampleDAG(), WithLegend([]LegendEntry{
		{Color: "var(--success)", Label: "completed"},
		{Color: "var(--error)", Label: "failed"},
	}))
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	if !strings.Contains(out, `<div class="graph-legend">`) || !strings.Contains(out, "completed") {
		t.Error("expected the legend block with its entries")
	}

	plain, err := Render(sampleDAG())
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	if strings.Contains(plain, `<div class="graph-legend">`) {
		t.Error("default render must have no legend block")
	}
}

func TestRender_EmptyHintAndSearch(t *testing.T) {
	t.Parallel()

	out, err := Render(DAG{}, WithEmptyHint("nothing built yet"), WithSearchable(true))
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	if !strings.Contains(out, "nothing built yet") {
		t.Error("expected the custom empty hint in the empty-state markup source")
	}

	if !strings.Contains(out, `type="search"`) {
		t.Error("expected the search input")
	}

	full, err := Render(sampleDAG(), WithSearchable(true), WithEmptyHint("unused"))
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	if strings.Contains(full, "unused") {
		t.Error("non-empty DAG must not embed the empty hint")
	}
}

func TestRender_DirectionMapping(t *testing.T) {
	t.Parallel()

	out, err := Render(sampleDAG(), WithDirection(DirectionRight))
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	if !strings.Contains(out, `direction: "LR"`) {
		t.Errorf("DirectionRight should map to the JS LR direction, got %s", snippet(out, `direction: "`))
	}
}

func TestWrite_Streams(t *testing.T) {
	t.Parallel()

	var buf strings.Builder
	if err := Write(&buf, sampleDAG(), WithTitle("Stream")); err != nil {
		t.Fatalf("Write failed: %v", err)
	}

	if !strings.Contains(buf.String(), "</html>") {
		t.Error("Write output is not a complete HTML page")
	}
}

func TestFindingsText(t *testing.T) {
	t.Parallel()

	issues := []Issue{{Kind: "self-loop", Subject: "a->a", Message: "loops"}}

	if got := FindingsText(issues); got != "self-loop: a->a — loops" {
		t.Errorf("unexpected FindingsText: %q", got)
	}

	if FindingsText(nil) != "" {
		t.Error("nil issues should format as empty text")
	}
}

// snippet extracts the rest of the line after the first occurrence of
// marker, for asserting on the rendered init call.
func snippet(s, marker string) string {
	idx := strings.Index(s, marker)
	if idx < 0 {
		return ""
	}

	end := strings.IndexByte(s[idx:], ')')
	if end < 0 {
		return s[idx:]
	}

	return s[idx : idx+end+1]
}
