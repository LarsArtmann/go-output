package tui

import (
	"os"
	"path/filepath"

	"github.com/larsartmann/go-output/daghtml"
	"github.com/larsartmann/go-output/nom"
)

// dagHTMLExportPath is the file the HTML export writes to (mirrors the DOT
// export's temp-file convention).
const dagHTMLExportPath = "go-output-dag.html"

// exportHTMLToTemp renders the dependency tree as an interactive daghtml
// page (self-contained HTML: inline CSS/JS, zoom/pan/trace, no network) to
// the OS temp dir and returns the path, or "" on failure.
func exportHTMLToTemp(tree *nom.DependencyTree) string {
	if tree == nil {
		return ""
	}

	dag := treeToDAGHTML(tree)
	if dag.NodeCount() == 0 {
		return ""
	}

	path := filepath.Join(os.TempDir(), dagHTMLExportPath)

	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return ""
	}
	defer f.Close()

	opts := []daghtml.Option{
		daghtml.WithTitle("go-output dependency DAG"),
		daghtml.WithSubtitle("exported from the go-output TUI — scroll to zoom, drag to pan, click a node to trace it"),
		daghtml.WithFindingsNotice(true),
		daghtml.WithSearchable(true),
	}

	if err := daghtml.Write(f, dag, opts...); err != nil {
		return ""
	}

	return path
}

// treeToDAGHTML converts the dependency tree into the daghtml data model.
// The tree's dependency edges (Deps) are the true DAG; display Parent/
// Children are layout-only and deliberately ignored. The all-pending
// neutral color keeps the export honest: activity STATUS lives in the TUI,
// and the export carries topology, not a stale status copy.
func treeToDAGHTML(tree *nom.DependencyTree) daghtml.DAG {
	nodes := tree.AllNodes()

	out := daghtml.DAG{
		Nodes: make([]daghtml.Node, 0, len(nodes)),
		Edges: make([]daghtml.Edge, 0),
	}

	seen := make(map[nom.ActivityID]bool, len(nodes))

	for _, node := range nodes {
		seen[node.ID] = true
		out.Nodes = append(out.Nodes, daghtml.Node{
			ID:      string(node.ID),
			Label:   string(node.ID),
			Color:   "var(--accent)",
			Tooltip: string(node.ID),
		})

		for _, dep := range node.Deps {
			out.Edges = append(out.Edges, daghtml.Edge{From: string(dep), To: string(node.ID)})
		}
	}

	// Drop edges whose endpoints never appeared as nodes (the same
	// tolerance the DOT export has implicitly).
	filtered := make([]daghtml.Edge, 0, len(out.Edges))
	for _, e := range out.Edges {
		if seen[nom.ActivityID(e.From)] && seen[nom.ActivityID(e.To)] {
			filtered = append(filtered, e)
		}
	}

	out.Edges = filtered

	return out
}
