package tui

import (
	"os"
	"strings"
	"testing"

	"github.com/larsartmann/go-output/nom"
)

func TestExportHTMLToTemp_NilTree(t *testing.T) {
	if got := exportHTMLToTemp(nil); got != "" {
		t.Errorf("nil tree should export nothing, got %q", got)
	}
}

func TestExportHTMLToTemp_WritesPage(t *testing.T) {
	tree := nom.NewDependencyTree()

	_ = tree.AddActivity("fetch", nil)
	_ = tree.AddActivity("parse", []nom.ActivityID{"fetch"})

	if err := tree.Build(); err != nil {
		t.Fatalf("Build failed: %v", err)
	}

	path := exportHTMLToTemp(tree)

	if path == "" {
		t.Fatal("export returned no path")
	}

	t.Cleanup(func() { _ = os.Remove(path) })

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("exported file unreadable: %v", err)
	}

	html := string(data)
	for _, want := range []string{"<!DOCTYPE html>", "dag-container", "initDAGGraph"} {
		if !strings.Contains(html, want) {
			t.Errorf("exported page missing %q", want)
		}
	}
}

func TestTreeToDAGHTML_IncludesPlaceholderDeps(t *testing.T) {
	tree := nom.NewDependencyTree()
	_ = tree.AddActivity("a", nil)
	_ = tree.AddActivity("b", []nom.ActivityID{"a"})
	// AddActivity auto-creates "ghost" as a structural placeholder node, so
	// the conversion carries it too — the export stays lossless against the
	// tree, and daghtml's own Validate can flag anything odd downstream.
	_ = tree.AddActivity("c", []nom.ActivityID{"ghost"})
	if err := tree.Build(); err != nil {
		t.Fatalf("Build failed: %v", err)
	}

	dag := treeToDAGHTML(tree)
	if dag.NodeCount() != 4 {
		t.Errorf("expected 4 nodes (including the placeholder), got %d", dag.NodeCount())
	}

	if dag.EdgeCount() != 2 {
		t.Errorf("expected 2 edges (a->b, ghost->c), got %d", dag.EdgeCount())
	}
}
