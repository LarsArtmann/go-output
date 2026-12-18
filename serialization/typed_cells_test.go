package serialization

import (
	"bytes"
	"strings"
	"testing"

	"github.com/charmbracelet/x/exp/golden"

	"github.com/larsartmann/go-output"
)

// typedCellTable mixes a typed row with plain-text rows, so every format has
// to tell the number 3 from the string "3".
func typedCellTable() *output.Table {
	data := output.NewTable([]string{"Name", "Count", "Ratio"})
	data.AddRow([]string{"Lint", "7", "0.1"})
	data.AddRowCells([]output.Cell{output.TextCell("Compile"), output.NumberCell(3), output.NumberCell(0.25)})
	data.AddRow([]string{"Test", "9", "0.5"})

	return data
}

func TestTypedCells_DataFormatsEmitNumbers(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		render func(*output.Table) (string, error)
		number string
		text   string
	}{
		{"json", RenderJSON, `"Count": 3`, `"Count": "7"`},
		{"yaml", RenderYAML, "Count: 3", `Count: "7"`},
		{"toml", RenderTOML, "Count = 3", "Count = '7'"},
		{"jsonl", RenderJSONL, `{"Count":3,`, `{"Count":"7",`},
	}

	for _, tt := range tests {
		out, err := tt.render(typedCellTable())
		if err != nil {
			t.Errorf("%s: %v", tt.name, err)

			continue
		}

		if !strings.Contains(out, tt.number) {
			t.Errorf("%s: typed row should carry %s as a number:\n%s", tt.name, tt.number, out)
		}

		if !strings.Contains(out, tt.text) {
			t.Errorf("%s: text row should keep its string %s:\n%s", tt.name, tt.text, out)
		}
	}
}

// Registry dispatch and the CQRS functions share one code path, typed cells
// included: both must stay byte-for-byte identical.
func TestTypedCells_RegistryMatchesCQRS(t *testing.T) {
	t.Parallel()

	tests := []struct {
		format output.Format
		render func(*output.Table) (string, error)
	}{
		{output.FormatJSON, RenderJSON},
		{output.FormatYAML, RenderYAML},
		{output.FormatTOML, RenderTOML},
		{output.FormatJSONL, RenderJSONL},
	}

	for _, tt := range tests {
		want, err := tt.render(typedCellTable())
		if err != nil {
			t.Fatalf("%s: %v", tt.format, err)
		}

		var buf bytes.Buffer

		err = output.RenderTable(typedCellTable(), tt.format, output.RenderOptions{Writer: &buf})
		if err != nil {
			t.Fatalf("%s: RenderTable: %v", tt.format, err)
		}

		if buf.String() != want {
			t.Errorf("%s: registry output differs from the CQRS output\nregistry:\n%s\ncqrs:\n%s",
				tt.format, buf.String(), want)
		}
	}
}

func TestTypedCells_LegacyRenderersEmitNumbers(t *testing.T) {
	t.Parallel()

	jsonRenderer := NewJSONTableRenderer()
	jsonRenderer.SetData(typedCellTable())

	out, err := jsonRenderer.Render()
	if err != nil {
		t.Fatalf("JSONTableRenderer.Render: %v", err)
	}

	if !strings.Contains(out, `"Count": 3`) {
		t.Errorf("JSONTableRenderer should emit the typed number:\n%s", out)
	}

	tomlRenderer := NewTOMLTableRenderer()
	tomlRenderer.SetData(typedCellTable())

	out, err = tomlRenderer.Render()
	if err != nil {
		t.Fatalf("TOMLTableRenderer.Render: %v", err)
	}

	if !strings.Contains(out, "Count = 3") {
		t.Errorf("TOMLTableRenderer should emit the typed number:\n%s", out)
	}

	jsonlRenderer := NewJSONLTableRenderer()
	jsonlRenderer.SetData(typedCellTable())

	out, err = jsonlRenderer.Render()
	if err != nil {
		t.Fatalf("JSONLTableRenderer.Render: %v", err)
	}

	if !strings.Contains(out, `{"Count":3,`) {
		t.Errorf("JSONLTableRenderer should emit the typed number:\n%s", out)
	}

	by, err := MarshalJSONLFromTable(typedCellTable())
	if err != nil {
		t.Fatalf("MarshalJSONLFromTable: %v", err)
	}

	if !strings.Contains(string(by), `{"Count":3,`) {
		t.Errorf("MarshalJSONLFromTable should emit the typed number:\n%s", by)
	}
}

// A row added through AddRowCells with text cells only is an ordinary text
// row: its output must equal the AddRow-built table's, format for format.
func TestTypedCells_TextCellsRenderLikeAddRow(t *testing.T) {
	t.Parallel()

	viaCells := output.NewTable([]string{"Name", "Count"})
	viaCells.AddRowCells([]output.Cell{output.TextCell("Compile"), output.TextCell("3")})

	viaAddRow := output.NewTable([]string{"Name", "Count"})
	viaAddRow.AddRow([]string{"Compile", "3"})

	if viaCells.HasTypedCells() {
		t.Fatal("text cells must not count as typed cells")
	}

	tests := []struct {
		name   string
		render func(*output.Table) (string, error)
	}{
		{"json", RenderJSON},
		{"yaml", RenderYAML},
		{"toml", RenderTOML},
		{"jsonl", RenderJSONL},
	}

	for _, tt := range tests {
		cellsOut, err := tt.render(viaCells)
		if err != nil {
			t.Errorf("%s: %v", tt.name, err)

			continue
		}

		addRowOut, err := tt.render(viaAddRow)
		if err != nil {
			t.Errorf("%s: %v", tt.name, err)

			continue
		}

		if cellsOut != addRowOut {
			t.Errorf("%s: AddRowCells(text...) output differs from AddRow output\ncells:\n%s\naddrow:\n%s",
				tt.name, cellsOut, addRowOut)
		}
	}
}

func TestGolden_CQRS_JSON_TypedCells(t *testing.T) {
	t.Parallel()

	out, err := RenderJSON(typedCellTable())
	if err != nil {
		t.Fatal(err)
	}

	golden.RequireEqual(t, []byte(out))
}

func TestGolden_CQRS_YAML_TypedCells(t *testing.T) {
	t.Parallel()

	out, err := RenderYAML(typedCellTable())
	if err != nil {
		t.Fatal(err)
	}

	golden.RequireEqual(t, []byte(out))
}

func TestGolden_CQRS_TOML_TypedCells(t *testing.T) {
	t.Parallel()

	out, err := RenderTOML(typedCellTable())
	if err != nil {
		t.Fatal(err)
	}

	golden.RequireEqual(t, []byte(out))
}

func TestGolden_CQRS_JSONL_TypedCells(t *testing.T) {
	t.Parallel()

	out, err := RenderJSONL(typedCellTable())
	if err != nil {
		t.Fatal(err)
	}

	golden.RequireEqual(t, []byte(out))
}
