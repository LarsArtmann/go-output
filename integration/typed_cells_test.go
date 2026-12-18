package integration

import (
	"bytes"
	"testing"

	"github.com/larsartmann/go-output"
)

// typedCellFixtures returns the same table twice: once with a typed number
// cell, once with that cell's text form as a plain string.
func typedCellFixtures() (typed *output.Table, plain *output.Table) {
	typed = output.NewTable([]string{"Name", "Count"})
	typed.AddRowCells([]output.Cell{output.TextCell("Compile"), output.NumberCell(3)})

	plain = output.NewTable([]string{"Name", "Count"})
	plain.AddRow([]string{"Compile", "3"})

	return typed, plain
}

// Only the data formats look at a cell's value; every other format reads the
// text form and must render a typed row exactly like a plain-text row.
func TestTypedCells_OnlyDataFormatsDiffer(t *testing.T) {
	t.Parallel()

	typed, plain := typedCellFixtures()

	dataFormats := map[output.Format]bool{
		output.FormatJSON:  true,
		output.FormatYAML:  true,
		output.FormatTOML:  true,
		output.FormatJSONL: true,
	}

	for _, format := range wantFormats {
		typedOut := renderTypedCells(t, format, typed)
		plainOut := renderTypedCells(t, format, plain)

		if dataFormats[format] {
			if typedOut == plainOut {
				t.Errorf("%s: a typed number must not render as the text %q", format, "3")
			}

			continue
		}

		if typedOut != plainOut {
			t.Errorf("%s: tabular output changed by a typed cell\ntyped:\n%s\nplain:\n%s", format, typedOut, plainOut)
		}
	}
}

func renderTypedCells(t *testing.T, format output.Format, data *output.Table) string {
	t.Helper()

	var buf bytes.Buffer

	err := output.RenderTable(data, format, output.RenderOptions{Writer: &buf, ColorMode: output.ColorModeNever})
	if err != nil {
		t.Fatalf("RenderTable %s: %v", format, err)
	}

	return buf.String()
}
