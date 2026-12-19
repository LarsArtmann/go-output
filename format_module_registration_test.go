package output

// The test in this file pins root's static format-provider table to the real
// registration call sites. The table drives every "import X to activate"
// hint, so a row that names the wrong module turns each hint into a lie.

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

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

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read %s (%s): %v", dir, role, err)
	}

	registrations := sourceRegistrations{
		table:   map[Format]bool{},
		unknown: map[Format]bool{},
		shapes:  map[Format][]Shape{},
	}

	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") ||
			strings.HasSuffix(name, "_test.go") || strings.HasSuffix(name, ".gen.go") {
			continue
		}

		path := filepath.Join(dir, name)

		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatalf("parse %s (%s): %v", path, role, err)
		}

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
				t.Errorf(
					"formatProviders[%q].table = %q, but %s registers the Table marshaler",
					format,
					provider.table,
					dir,
				)
			}
		}

		for format := range registrations.unknown {
			assertSingleSite(t, unknownSites, format, dir, "unknown-data renderer")

			provider, known := formatProviders[format]
			switch {
			case !known:
				t.Errorf(
					"%s registers an unknown-data renderer for %q, but formatProviders has no entry for it",
					dir,
					format,
				)
			case provider.unknown != dir:
				t.Errorf(
					"formatProviders[%q].unknown = %q, but %s registers the unknown-data renderer",
					format,
					provider.unknown,
					dir,
				)
			}
		}

		for format, shapes := range registrations.shapes {
			if !slices.Equal(shapes, format.Shapes()) {
				t.Errorf(
					"%s declares shapes %v for %q, but root's registry says %v",
					dir,
					shapes,
					format,
					format.Shapes(),
				)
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
			t.Errorf(
				"formatProviders[%q].table = %q, but no module registers a Table marshaler for it",
				format,
				provider.table,
			)
		}

		if provider.unknown != "" && unknownSites[format] == "" {
			t.Errorf(
				"formatProviders[%q].unknown = %q, but no module registers an unknown-data renderer for it",
				format,
				provider.unknown,
			)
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
