package output

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"testing"
)

func TestNumberCell_TextIsShortestDecimal(t *testing.T) {
	t.Parallel()

	// Runtime addition, not a constant expression: Go evaluates constant
	// arithmetic exactly, which would land on the clean 0.3 instead of the
	// sum's real float64 value.
	tenth, fifth := 0.1, 0.2

	tests := []struct {
		number float64
		text   string
	}{
		{number: 3, text: "3"},
		{number: 1.5, text: "1.5"},
		{number: -0.25, text: "-0.25"},
		{number: tenth + fifth, text: "0.30000000000000004"},
		{number: 1e6, text: "1000000"},
		{number: 1e21, text: "1000000000000000000000"},
		{number: 1e-7, text: "0.0000001"},
		{number: math.Copysign(0, -1), text: "-0"},
	}

	for _, tt := range tests {
		cell := NumberCell(tt.number)
		if got := cell.String(); got != tt.text {
			t.Errorf("NumberCell(%v).String() = %q, want %q", tt.number, got, tt.text)
		}

		if !cell.IsNumber() {
			t.Errorf("NumberCell(%v).IsNumber() = false, want true", tt.number)
		}

		if got, ok := cell.Value().(float64); !ok || got != tt.number {
			t.Errorf("NumberCell(%v).Value() = %#v, want float64 %v", tt.number, cell.Value(), tt.number)
		}
	}
}

func TestTextCell(t *testing.T) {
	t.Parallel()

	cell := TextCell("3")

	if cell.String() != "3" {
		t.Errorf("String() = %q, want %q", cell.String(), "3")
	}

	if cell.IsNumber() {
		t.Error("a text cell holding digits is still text: IsNumber() = true, want false")
	}

	if got, ok := cell.Value().(string); !ok || got != "3" {
		t.Errorf("Value() = %#v, want string %q", cell.Value(), "3")
	}
}

func TestCell_ZeroValueIsEmptyText(t *testing.T) {
	t.Parallel()

	var cell Cell

	if cell != TextCell("") {
		t.Errorf("zero Cell = %#v, want the empty text cell", cell)
	}

	if cell.String() != "" || cell.Value() != "" || cell.IsNumber() {
		t.Errorf("zero Cell renders as %#v, want an empty text cell", cell)
	}
}

func TestTable_AddRowCells(t *testing.T) {
	t.Parallel()

	data := NewTable([]string{"Name", "Count"})
	data.AddRowCells([]Cell{TextCell("Compile"), NumberCell(3)})

	if len(data.Rows) != 1 || data.Rows[0][0] != "Compile" || data.Rows[0][1] != "3" {
		t.Fatalf("Rows = %v, want the cells' text forms [[Compile 3]]", data.Rows)
	}

	if !data.HasTypedCells() {
		t.Error("HasTypedCells() = false, want true")
	}

	assertValueRows(t, data.ToValueMapSlice(), []map[string]any{{"Name": "Compile", "Count": float64(3)}})

	if got := data.ToMapSlice()[0]["Count"]; got != "3" {
		t.Errorf("ToMapSlice()[0][\"Count\"] = %q, want the text form %q", got, "3")
	}

	if err := data.Validate(); err != nil {
		t.Errorf("Validate() = %v, want nil", err)
	}
}

func TestTable_TypedAndTextRowsInterleave(t *testing.T) {
	t.Parallel()

	data := NewTable([]string{"Name", "Count"})
	data.AddRow([]string{"Lint", "7"})
	data.AddRowCells([]Cell{TextCell("Compile"), NumberCell(3)})

	err := data.AddRowChecked([]string{"Test", "9"})
	if err != nil {
		t.Fatalf("AddRowChecked: %v", err)
	}

	data.AddRowCells([]Cell{TextCell("Link"), NumberCell(1.5)})

	if data.RowCount() != 4 {
		t.Fatalf("RowCount() = %d, want 4", data.RowCount())
	}

	assertValueRows(t, data.ToValueMapSlice(), []map[string]any{
		{"Name": "Lint", "Count": "7"},
		{"Name": "Compile", "Count": float64(3)},
		{"Name": "Test", "Count": "9"},
		{"Name": "Link", "Count": float64(1.5)},
	})
}

func TestTable_TextOnlyRowsHaveNoTypedCells(t *testing.T) {
	t.Parallel()

	data := NewTable([]string{"Name", "Count"})
	data.AddRow([]string{"Lint", "7"})
	data.AddRowCells([]Cell{TextCell("Compile"), TextCell("3")})

	if data.HasTypedCells() {
		t.Error("HasTypedCells() = true for a table holding strings only, want false")
	}

	assertValueRows(t, data.ToValueMapSlice(), []map[string]any{
		{"Name": "Lint", "Count": "7"},
		{"Name": "Compile", "Count": "3"},
	})
}

// Rows is public and stays the source of truth: a typed cell applies only
// while it still describes the string in Rows.
func TestTable_EditedRowsDegradeToText(t *testing.T) {
	t.Parallel()

	data := NewTable([]string{"Name", "Count"})
	data.AddRowCells([]Cell{TextCell("Compile"), NumberCell(3)})

	data.Rows[0][1] = "3 files"

	if got := data.ToValueMapSlice()[0]["Count"]; got != "3 files" {
		t.Errorf("edited cell = %#v, want the edited text", got)
	}

	if data.HasTypedCells() {
		t.Error("HasTypedCells() = true after every typed cell was edited away, want false")
	}

	data.Rows[0][1] = "3"

	if got, ok := data.ToValueMapSlice()[0]["Count"].(float64); !ok || got != 3 {
		t.Errorf("restored cell = %#v, want the number 3 again", got)
	}

	data.Rows = append(data.Rows, []string{"Test", "9"})

	assertValueRows(t, data.ToValueMapSlice(), []map[string]any{
		{"Name": "Compile", "Count": float64(3)},
		{"Name": "Test", "Count": "9"},
	})

	data.Rows = data.Rows[:0]

	if data.HasTypedCells() || len(data.ToValueMapSlice()) != 0 {
		t.Errorf("truncated table: HasTypedCells() = %v, %d value rows; want false and 0",
			data.HasTypedCells(), len(data.ToValueMapSlice()))
	}
}

func TestTableNil_TypedCellMethods(t *testing.T) {
	t.Parallel()

	var data *Table

	if data.HasTypedCells() {
		t.Error("nil table: HasTypedCells() = true, want false")
	}

	if got := data.ToValueMapSlice(); got != nil {
		t.Errorf("nil table: ToValueMapSlice() = %v, want nil", got)
	}
}

func TestAddRowCellsChecked(t *testing.T) {
	t.Parallel()

	data := NewTable([]string{"Name", "Count"})

	err := data.AddRowCellsChecked([]Cell{TextCell("Compile")})
	if !errors.Is(err, ErrColumnMismatch) {
		t.Fatalf("short row: err = %v, want ErrColumnMismatch", err)
	}

	if data.RowCount() != 0 {
		t.Errorf("rejected row was added: RowCount() = %d, want 0", data.RowCount())
	}

	err = data.AddRowCellsChecked([]Cell{TextCell("Compile"), NumberCell(3)})
	if err != nil {
		t.Fatalf("matching row: err = %v, want nil", err)
	}

	if !data.HasTypedCells() {
		t.Error("accepted row is missing its typed cell")
	}

	unheaded := NewTable(nil)
	if err := unheaded.AddRowCellsChecked([]Cell{TextCell("a"), NumberCell(1)}); err != nil {
		t.Errorf("no headers: err = %v, want nil (validation deferred to Validate)", err)
	}
}

func TestTableStore_AddRowKeepsTypedRowsAligned(t *testing.T) {
	t.Parallel()

	data := NewTable([]string{"Name", "Count"})
	data.AddRowCells([]Cell{TextCell("Compile"), NumberCell(3)})

	store := &TableStore{}
	store.SetData(data)
	store.AddRow([]string{"Test", "9"})

	assertValueRows(t, store.Data().ToValueMapSlice(), []map[string]any{
		{"Name": "Compile", "Count": float64(3)},
		{"Name": "Test", "Count": "9"},
	})
}

func TestTableBuilder_AddRowCells(t *testing.T) {
	t.Parallel()

	tbl := NewTableBuilder().
		SetHeaders("Name", "Count").
		AddRow("Lint", "7").
		AddRowCells(TextCell("Compile"), NumberCell(3)).
		AddRows([]string{"Test", "9"}, []string{"Link", "11"}).
		AddRowCells(TextCell("Package"), NumberCell(0.5)).
		Build()

	assertValueRows(t, tbl.ToValueMapSlice(), []map[string]any{
		{"Name": "Lint", "Count": "7"},
		{"Name": "Compile", "Count": float64(3)},
		{"Name": "Test", "Count": "9"},
		{"Name": "Link", "Count": "11"},
		{"Name": "Package", "Count": float64(0.5)},
	})

	if tbl.Rows[4][1] != "0.5" {
		t.Errorf("Rows[4][1] = %q, want the text form %q", tbl.Rows[4][1], "0.5")
	}
}

func TestTableBuilder_BuildCopiesTypedCells(t *testing.T) {
	t.Parallel()

	builder := NewTableBuilder().SetHeaders("Name", "Count").AddRowCells(TextCell("Compile"), NumberCell(3))

	first := builder.Build()

	builder.AddRowCells(TextCell("Test"), NumberCell(9))

	if first.RowCount() != 1 {
		t.Fatalf("earlier Build() now has %d rows, want 1", first.RowCount())
	}

	assertValueRows(t, first.ToValueMapSlice(), []map[string]any{{"Name": "Compile", "Count": float64(3)}})

	second := builder.Build()

	if second.RowCount() != 2 {
		t.Fatalf("second Build() has %d rows, want 2", second.RowCount())
	}

	if got, ok := second.ToValueMapSlice()[1]["Count"].(float64); !ok || got != 9 {
		t.Errorf("second row Count = %#v, want float64 9", second.ToValueMapSlice()[1]["Count"])
	}
}

func assertValueRows(t *testing.T, got, want []map[string]any) {
	t.Helper()

	if len(got) != len(want) {
		t.Fatalf("got %d value rows, want %d: %v", len(got), len(want), got)
	}

	for i := range want {
		if !maps.Equal(got[i], want[i]) {
			t.Errorf("row %d: got %v, want %v", i, got[i], want[i])
		}
	}
}

func ExampleCell() {
	for _, cell := range []Cell{TextCell("Compile"), NumberCell(1.5)} {
		fmt.Printf("%s (%T)\n", cell, cell.Value())
	}

	// Output:
	// Compile (string)
	// 1.5 (float64)
}
