package output

// modulePath is the import path of this module. Every sub-module that
// provides a format lives directly beneath it.
const modulePath = "github.com/larsartmann/go-output"

// formatProvider names the sub-modules whose import registers a built-in
// format's dispatch paths. Root ships the registries but registers no format
// itself (the Core Invariant), so a program that imports only root has no
// renderer for any built-in format; these names let UnsupportedFormatError
// point at the missing import instead of failing with a bare "not
// supported".
//
// integration/format_docs_test.go pins this table against the registration
// call sites in the sub-modules and against the format tables in README.md
// and on the website.
type formatProvider struct {
	// table is the sub-module whose init registers the Table marshaler
	// (the RenderTable path). Every built-in format has one.
	table string

	// unknown is the sub-module whose init registers the renderer for
	// arbitrary data (the RenderUnknown path). Empty when the format
	// renders Table data only.
	unknown string
}

//nolint:gochecknoglobals // Static lookup table; written once at init, never mutated.
var formatProviders = map[Format]formatProvider{
	FormatTable:    {table: "table"},
	FormatJSON:     {table: "serialization", unknown: "serialization"},
	FormatCSV:      {table: "delimited"},
	FormatTSV:      {table: "delimited"},
	FormatMarkdown: {table: "markdown"},
	FormatXML:      {table: "markup"},
	FormatD2:       {table: "d2"},
	FormatYAML:     {table: "serialization", unknown: "serialization"},
	FormatHTML:     {table: "markup"},
	FormatTree:     {table: "tree"},
	FormatMermaid:  {table: "graph"},
	FormatDOT:      {table: "graph"},
	FormatJSONL:    {table: "serialization", unknown: "serialization"},
	FormatAsciiDoc: {table: "markup"},
	FormatTOML:     {table: "serialization", unknown: "serialization"},
	FormatPlantUML: {table: "plantuml"},
}

func moduleImportPath(module string) string {
	return modulePath + "/" + module
}

// ActivatingModule reports the import path of the sub-module whose import
// registers format's Table renderer, e.g.
// "github.com/larsartmann/go-output/serialization" for FormatJSON. ok is
// false for formats root does not know, such as a custom format a program
// registered itself with RegisterTableMarshaler.
func ActivatingModule(format Format) (importPath string, ok bool) {
	provider, known := formatProviders[format]
	if !known {
		return "", false
	}

	return moduleImportPath(provider.table), true
}
