package output

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// The tests in this file pin the repository's user-facing docs to the code
// they describe. Each restated fact is checked against its source of truth,
// because every drift class below has shipped at least once: a format table
// naming the wrong module, a Go version the modules no longer accept, and a
// workspace template Go rejects.

const (
	readmePath          = "README.md"
	websiteDocsPath     = "website/src/content/docs"
	workspaceTemplate   = "go.work.example"
	architectureDocPath = "docs/FORMAT_ARCHITECTURE.md"
	rootImportPathDocs  = "github.com/larsartmann/go-output"
)

// repositoryRoot returns the directory of this package's sources, which is
// the repository root. Tests reading repository files skip when the sources
// are not on disk (a trimpath build, or a packaged module without docs).
func repositoryRoot(t *testing.T) string {
	t.Helper()

	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Skip("cannot locate the test sources")
	}

	root := filepath.Dir(file)
	if _, err := os.Stat(filepath.Join(root, workspaceTemplate)); err != nil {
		t.Skipf("repository files are not available next to the test sources: %v", err)
	}

	return root
}

func readFile(t *testing.T, path string) string {
	t.Helper()

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}

	return string(content)
}

// docFormatRow is one row of the format table the README and the website
// publish: a format, the shapes it is marked for, and its module.
type docFormatRow struct {
	format Format
	shapes []Shape
	module string
	line   int
}

func parseFormatTable(t *testing.T, path string) []docFormatRow {
	t.Helper()

	lines := strings.Split(readFile(t, path), "\n")

	header := slices.IndexFunc(lines, func(line string) bool {
		return strings.HasPrefix(line, "| Format") && strings.Contains(line, "| Module")
	})
	if header < 0 {
		t.Fatalf("%s: no format table with a Module column", path)
	}

	var rows []docFormatRow

	for i := header + 2; i < len(lines) && strings.HasPrefix(lines[i], "|"); i++ {
		cells := strings.Split(lines[i], "|")
		if len(cells) < 6 {
			t.Fatalf("%s:%d: format row has %d cells, want at least 6", path, i+1, len(cells))
		}

		rows = append(rows, docFormatRow{
			format: Format(strings.Trim(strings.TrimSpace(cells[1]), "`")),
			shapes: markedShapes(t, cells[2:5], path, i+1),
			module: strings.TrimSpace(cells[5]),
			line:   i + 1,
		})
	}

	if len(rows) == 0 {
		t.Fatalf("%s: format table has no rows", path)
	}

	return rows
}

func markedShapes(t *testing.T, cells []string, path string, line int) []Shape {
	t.Helper()

	shapes := make([]Shape, 0, len(AllShapes))

	for i, shape := range AllShapes {
		if strings.Contains(cells[i], "✅") {
			shapes = append(shapes, shape)
		}
	}

	for _, cell := range cells {
		if trimmed := strings.TrimSpace(cell); trimmed != "" && !strings.Contains(trimmed, "✅") {
			t.Errorf("%s:%d: shape cell %q is neither a check mark nor empty", path, line, trimmed)
		}
	}

	return shapes
}

func TestDocs_FormatTablesMatchRegistry(t *testing.T) {
	t.Parallel()

	root := repositoryRoot(t)

	for _, doc := range []string{readmePath, websiteDocsPath + "/format-matrix.mdx"} {
		t.Run(doc, func(t *testing.T) {
			t.Parallel()

			path := filepath.Join(root, doc)
			rows := parseFormatTable(t, path)

			if len(rows) != len(AllFormats) {
				t.Errorf("%s: format table lists %d formats, want all %d", doc, len(rows), len(AllFormats))
			}

			documented := map[Format]bool{}

			for _, row := range rows {
				if documented[row.format] {
					t.Errorf("%s:%d: format %q is listed twice", doc, row.line, row.format)
				}

				documented[row.format] = true

				assertDocumentedFormat(t, doc, row)
			}
		})
	}
}

// assertDocumentedFormat checks one format-table row against the registry:
// the module column names the activating sub-module and every shape column
// matches what the format declares.
func assertDocumentedFormat(t *testing.T, doc string, row docFormatRow) {
	t.Helper()

	importPath, known := ActivatingModule(row.format)
	if !known {
		t.Errorf("%s:%d: lists format %q, which root does not define", doc, row.line, row.format)

		return
	}

	if want := strings.TrimPrefix(importPath, modulePath+"/"); row.module != want {
		t.Errorf("%s:%d: module for %q is %q, want %q", doc, row.line, row.format, row.module, want)
	}

	for _, shape := range AllShapes {
		if marked := slices.Contains(row.shapes, shape); marked != row.format.Supports(shape) {
			t.Errorf("%s:%d: %s column for %q is marked %v, but the registry says %v",
				doc, row.line, shape, row.format, marked, row.format.Supports(shape))
		}
	}
}

// docs/FORMAT_ARCHITECTURE.md carries a third copy of the shape matrix. It
// marks support with a plain "Y" and has no module column, so it gets its own
// reader instead of the check-mark parser.
func TestDocs_ArchitectureShapeMatrixMatchesRegistry(t *testing.T) {
	t.Parallel()

	doc := architectureDocPath
	lines := strings.Split(readFile(t, filepath.Join(repositoryRoot(t), doc)), "\n")
	seen := map[Format]bool{}

	for i, line := range lines {
		cells := strings.Split(line, "|")
		// Leading and trailing empty parts, the format cell, one cell per shape.
		if len(cells) != 3+len(AllShapes) {
			continue
		}

		format := Format(strings.TrimSpace(cells[1]))
		if !slices.Contains(AllFormats, format) {
			continue
		}

		seen[format] = true

		for j, shape := range AllShapes {
			marked := strings.TrimSpace(cells[2+j]) == "Y"
			if marked != format.Supports(shape) {
				t.Errorf("%s:%d: %s column for %q is marked %v, but the registry says %v",
					doc, i+1, shape, format, marked, format.Supports(shape))
			}
		}
	}

	for _, format := range AllFormats {
		if !seen[format] {
			t.Errorf("%s: shape matrix has no row for %q", doc, format)
		}
	}
}

func TestDocs_GoVersionMatchesGoMod(t *testing.T) {
	t.Parallel()

	root := repositoryRoot(t)
	version := goDirective(t, readFile(t, filepath.Join(root, "go.mod")))

	statements := []struct{ path, phrase string }{
		{readmePath, "Requires Go " + version + "+."},
		{readmePath, "Enter dev shell (Go " + version + ", golangci-lint, gopls)"},
		{websiteDocsPath + "/getting-started/installation.mdx", "Go " + version + " or later"},
		{websiteDocsPath + "/contributing.mdx", "Enter dev shell (Go " + version + ", golangci-lint, gopls)"},
		{workspaceTemplate, "go " + version},
	}

	for _, statement := range statements {
		if !strings.Contains(readFile(t, filepath.Join(root, statement.path)), statement.phrase) {
			t.Errorf("%s must state %q: go.mod declares go %s and every module follows it",
				statement.path, statement.phrase, version)
		}
	}
}

func goDirective(t *testing.T, goMod string) string {
	t.Helper()

	match := regexp.MustCompile(`(?m)^go (\d+\.\d+)`).FindStringSubmatch(goMod)
	if len(match) != 2 {
		t.Fatalf("no `go X.Y` directive in go.mod")
	}

	return match[1]
}

// Every documented import path below the module path must name a directory
// that exists, so a renamed or deleted module cannot linger in the docs.
func TestDocs_ImportPathsResolveToDirectories(t *testing.T) {
	t.Parallel()

	root := repositoryRoot(t)
	importPathPattern := regexp.MustCompile("`" + regexp.QuoteMeta(rootImportPathDocs) + `/([A-Za-z0-9_-]+)`)

	for _, doc := range []string{
		readmePath,
		websiteDocsPath + "/getting-started/installation.mdx",
		websiteDocsPath + "/format-matrix.mdx",
		architectureDocPath,
	} {
		for _, match := range importPathPattern.FindAllStringSubmatch(readFile(t, filepath.Join(root, doc)), -1) {
			if _, err := os.Stat(filepath.Join(root, match[1])); err != nil {
				t.Errorf(
					"%s documents import path %s/%s, but no such directory exists",
					doc,
					rootImportPathDocs,
					match[1],
				)
			}
		}
	}
}
