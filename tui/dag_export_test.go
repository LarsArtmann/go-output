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

func TestTreeToDAGHTML_DropsDanglingEdges(t *testing.T) {
	tree := nom.NewDependencyTree()
	_ = tree.AddActivity("a", nil)
	_ = tree.AddActivity("b", []nom.ActivityID{"a"})
	// A dep declared without its node: AddActivity creates it, so simulate
	// the dangling case at the conversion level instead.
	_ = tree.AddActivity("c", []nom.ActivityID{"ghost"})
	if err := tree.Build(); err != nil {
		t.Fatalf("Build failed: %v", err)
	}

	dag := treeToDAGHTML(tree)
	if dag.NodeCount() != 3 {
		t.Errorf("expected 3 nodes, got %d", dag.NodeCount())
	}

	if dag.EdgeCount() != 2 {
		t.Errorf("expected 2 valid edges (a->b, a?->c chain), got %d", dag.EdgeCount())
	}
}
