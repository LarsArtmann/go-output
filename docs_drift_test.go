package output

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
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

// stringConstants maps the string constants declared in path to their
// values, e.g. "FormatJSON" -> "json".
func stringConstants(t *testing.T, path string) map[string]string {
	t.Helper()

	file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	if err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}

	constants := map[string]string{}

	for _, decl := range file.Decls {
		genDecl, ok := decl.(*ast.GenDecl)
		if !ok || genDecl.Tok != token.CONST {
			continue
		}

		for _, spec := range genDecl.Specs {
			valueSpec, ok := spec.(*ast.ValueSpec)
			if !ok || len(valueSpec.Names) != 1 || len(valueSpec.Values) != 1 {
				continue
			}

			literal, ok := valueSpec.Values[0].(*ast.BasicLit)
			if !ok || literal.Kind != token.STRING {
				continue
			}

			value, err := strconv.Unquote(literal.Value)
			if err != nil {
				t.Fatalf("unquote %s in %s: %v", literal.Value, path, err)
			}

			constants[valueSpec.Names[0].Name] = value
		}
	}

	return constants
}

// moduleDirectories lists every sub-module below root, one or two levels
// deep, that carries its own go.mod.
func moduleDirectories(t *testing.T, root string) []string {
	t.Helper()

	topLevel, err := os.ReadDir(root)
	if err != nil {
		t.Fatalf("read %s: %v", root, err)
	}

	var dirs []string

	for _, entry := range topLevel {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") || entry.Name() == "website" {
			continue
		}

		dir := filepath.Join(root, entry.Name())

		if hasGoMod(dir) {
			dirs = append(dirs, entry.Name())
		}

		nested, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("read %s: %v", dir, err)
		}

		for _, child := range nested {
			if child.IsDir() && hasGoMod(filepath.Join(dir, child.Name())) {
				dirs = append(dirs, entry.Name()+"/"+child.Name())
			}
		}
	}

	slices.Sort(dirs)

	return dirs
}

func hasGoMod(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, "go.mod"))

	return err == nil
}

// registrationFunctions are root's registry entry points. A call to one of
// them in a module's non-test sources is what activates a format there.
var registrationFunctions = []string{
	"RegisterTableMarshaler",
	"RegisterUnknownRenderer",
	"RegisterFormatShapes",
}

// sourceRegistrations is what one module's non-test sources register with
// root: which formats get a Table marshaler, which get an unknown-data
// renderer, and which shapes each format declares.
type sourceRegistrations struct {
	table   map[Format]bool
	unknown map[Format]bool
	shapes  map[Format][]Shape
}

func parseRegistrations(
	t *testing.T,
	dir string,
	role string,
	formatConstants, shapeConstants map[string]string,
) sourceRegistrations {
	t.Helper()

	fset := token.NewFileSet()

	packages, err := parser.ParseDir(fset, dir, func(info fs.FileInfo) bool {
		return !strings.HasSuffix(info.Name(), "_test.go") && !strings.HasSuffix(info.Name(), ".gen.go")
	}, 0)
	if err != nil {
		t.Fatalf("parse %s (%s): %v", dir, role, err)
	}

	registrations := sourceRegistrations{
		table:   map[Format]bool{},
		unknown: map[Format]bool{},
		shapes:  map[Format][]Shape{},
	}

	for _, pkg := range packages {
		for _, file := range pkg.Files {
			rootName := rootImportName(file)

			ast.Inspect(file, func(node ast.Node) bool {
				call, ok := node.(*ast.CallExpr)
				if !ok || len(call.Args) == 0 {
					return true
				}

				callee, ok := call.Fun.(*ast.SelectorExpr)
				if !ok || !isPackageIdent(callee.X, rootName) {
					return true
				}

				if !slices.Contains(registrationFunctions, callee.Sel.Name) {
					return true
				}

				format := registeredFormat(t, call.Args[0], rootName, formatConstants, callee.Sel.Name,
					fset.Position(call.Pos()).Filename)

				switch callee.Sel.Name {
				case "RegisterTableMarshaler":
					registrations.table[format] = true
				case "RegisterUnknownRenderer":
					registrations.unknown[format] = true
				case "RegisterFormatShapes":
					registrations.shapes[format] = registeredShapes(t, call.Args[1:], rootName, shapeConstants, format)
				}

				return true
			})
		}
	}

	return registrations
}

// rootImportName returns the identifier a file uses for root's import path
// ("output" unless aliased), or "" when the file does not import root.
func rootImportName(file *ast.File) string {
	for _, spec := range file.Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err != nil || path != modulePath {
			continue
		}

		if spec.Name != nil {
			return spec.Name.Name
		}

		return "output"
	}

	return ""
}

func isPackageIdent(expr ast.Expr, name string) bool {
	ident, ok := expr.(*ast.Ident)

	return ok && name != "" && ident.Name == name
}

func registeredFormat(
	t *testing.T,
	arg ast.Expr,
	rootName string,
	constants map[string]string,
	callee string,
	file string,
) Format {
	t.Helper()

	selector, ok := arg.(*ast.SelectorExpr)
	if !ok || !isPackageIdent(selector.X, rootName) {
		t.Fatalf("%s: %s is called with a format root cannot resolve statically", file, callee)
	}

	value, known := constants[selector.Sel.Name]
	if !known {
		t.Fatalf("%s: %s references unknown format constant %s", file, callee, selector.Sel.Name)
	}

	return Format(value)
}

func registeredShapes(
	t *testing.T,
	args []ast.Expr,
	rootName string,
	constants map[string]string,
	format Format,
) []Shape {
	t.Helper()

	shapes := make([]Shape, 0, len(args))

	for _, arg := range args {
		selector, ok := arg.(*ast.SelectorExpr)
		if !ok || !isPackageIdent(selector.X, rootName) {
			t.Fatalf("RegisterFormatShapes(%q) is called with a shape root cannot resolve statically", format)
		}

		value, known := constants[selector.Sel.Name]
		if !known {
			t.Fatalf("RegisterFormatShapes(%q) references unknown shape constant %s", format, selector.Sel.Name)
		}

		shapes = append(shapes, Shape(value))
	}

	return shapes
}

// formatProviders is documentation-as-code: root never imports the
// sub-modules it names, so the table is only honest while it agrees with the
// registration call sites. This test parses those call sites directly — no
// sub-module import, so root's go.mod stays clean.
func TestFormatProviders_MatchRegistrationSites(t *testing.T) {
	t.Parallel()

	root := repositoryRoot(t)
	formatConstants := stringConstants(t, filepath.Join(root, "format.go"))
	shapeConstants := stringConstants(t, filepath.Join(root, "shape.go"))

	tableSites := map[Format]string{}
	unknownSites := map[Format]string{}

	for _, dir := range append([]string{"."}, moduleDirectories(t, root)...) {
		registrations := parseRegistrations(t, filepath.Join(root, dir), dir, formatConstants, shapeConstants)

		for format := range registrations.table {
			assertSingleSite(t, tableSites, format, dir, "Table marshaler")

			provider, known := formatProviders[format]
			switch {
			case !known:
				t.Errorf("%s registers a Table marshaler for %q, but formatProviders has no entry for it", dir, format)
			case provider.table != dir:
				t.Errorf("formatProviders[%q].table = %q, but %s registers the Table marshaler", format, provider.table, dir)
			}
		}

		for format := range registrations.unknown {
			assertSingleSite(t, unknownSites, format, dir, "unknown-data renderer")

			provider, known := formatProviders[format]
			switch {
			case !known:
				t.Errorf("%s registers an unknown-data renderer for %q, but formatProviders has no entry for it", dir, format)
			case provider.unknown != dir:
				t.Errorf("formatProviders[%q].unknown = %q, but %s registers the unknown-data renderer", format, provider.unknown, dir)
			}
		}

		for format, shapes := range registrations.shapes {
			if !slices.Equal(shapes, format.Shapes()) {
				t.Errorf("%s declares shapes %v for %q, but root's registry says %v", dir, shapes, format, format.Shapes())
			}
		}
	}

	for _, format := range AllFormats {
		provider, known := formatProviders[format]
		if !known {
			t.Errorf("formatProviders has no entry for built-in format %q", format)
			continue
		}

		if tableSites[format] == "" {
			t.Errorf("formatProviders[%q].table = %q, but no module registers a Table marshaler for it", format, provider.table)
		}

		if provider.unknown != "" && unknownSites[format] == "" {
			t.Errorf("formatProviders[%q].unknown = %q, but no module registers an unknown-data renderer for it", format, provider.unknown)
		}
	}
}

func assertSingleSite(t *testing.T, sites map[Format]string, format Format, dir, what string) {
	t.Helper()

	if first := sites[format]; first != "" {
		t.Errorf("%q has a %s in both %s and %s", format, what, first, dir)
	}

	sites[format] = dir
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

				importPath, known := ActivatingModule(row.format)
				if !known {
					t.Errorf("%s:%d: lists format %q, which root does not define", doc, row.line, row.format)
					continue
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
		})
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
				t.Errorf("%s documents import path %s/%s, but no such directory exists", doc, rootImportPathDocs, match[1])
			}
		}
	}
}
