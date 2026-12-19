package output

import (
	"fmt"
	"slices"
)

// AddRowCells adds a row of typed cells to the table data. The row's text
// form lands in Rows, so every tabular renderer shows it unchanged, while
// data formats emit each cell's value instead (see [Table.ToValueMapSlice]).
//
// Like AddRow, this method does NOT validate the row's column count; use
// AddRowCellsChecked to return an error, or call Validate before rendering.
func (d *Table) AddRowCells(cells []Cell) {
	d.startCellAnnotations()

	d.cells = append(d.cells, cells)
	d.Rows = append(d.Rows, cellTexts(cells))
}

// AddRowCellsChecked adds a row of typed cells and returns an error if the
// row's column count does not match the header count. It is the typed-row
// counterpart of AddRowChecked and returns the same ErrColumnMismatch.
//
// Returns nil if no headers are set, deferring validation to Validate().
func (d *Table) AddRowCellsChecked(cells []Cell) error {
	if len(d.Headers) > 0 && len(cells) != len(d.Headers) {
		return fmt.Errorf("%w: row has %d columns, expected %d",
			ErrColumnMismatch, len(cells), len(d.Headers))
	}

	d.AddRowCells(cells)

	return nil
}

// HasTypedCells reports whether any row carries a cell whose value is not a
// string. Data formats use it to marshal value maps instead of the string
// maps of ToMapSlice; for a table without typed cells both marshal
// identically.
func (d *Table) HasTypedCells() bool {
	if d == nil {
		return false
	}

	for row := range min(len(d.cells), len(d.Rows)) {
		for col := range min(len(d.cells[row]), len(d.Rows[row])) {
			if _, ok := d.numberAt(row, col); ok {
				return true
			}
		}
	}

	return false
}

// ToValueMapSlice converts Table to a slice of maps (header→cell value) for
// data formats: a typed cell contributes its value (a number stays a
// number), every other cell its string. Returns nil if data is nil or has no
// headers.
//
// Rows is the single source of truth for cell content. A typed cell applies
// only while its text form still equals the string in Rows, so a row that
// was edited through Rows, or appended there directly, falls back to that
// text instead of the two disagreeing.
func (d *Table) ToValueMapSlice() []map[string]any {
	if d == nil || len(d.Headers) == 0 {
		return nil
	}

	result := make([]map[string]any, 0, len(d.Rows))

	for i, row := range d.Rows {
		m := make(map[string]any, len(d.Headers))

		for j, header := range d.Headers {
			if j < len(row) {
				m[header] = d.cellValue(i, j, row[j])
			}
		}

		result = append(result, m)
	}

	return result
}

func (d *Table) cellValue(row, col int, text string) any {
	if number, ok := d.numberAt(row, col); ok {
		return number
	}

	return text
}

// numberAt returns the number annotating Rows[row][col], provided a typed
// cell sits there and still describes the string in Rows.
func (d *Table) numberAt(row, col int) (float64, bool) {
	if row >= len(d.cells) || row >= len(d.Rows) {
		return 0, false
	}

	cell := d.cells[row]
	if col >= len(cell) || col >= len(d.Rows[row]) {
		return 0, false
	}

	if !cell[col].IsNumber() || cell[col].String() != d.Rows[row][col] {
		return 0, false
	}

	return cell[col].number, true
}

// startCellAnnotations switches the table to typed storage: cells gets one
// entry per existing row (nil for the text rows added so far), so row
// indexes stay aligned from here on.
func (d *Table) startCellAnnotations() {
	if d.cells == nil {
		d.cells = make([][]Cell, 0, len(d.Rows)+1)
	}

	for len(d.cells) < len(d.Rows) {
		d.cells = append(d.cells, nil)
	}
}

// cloneCells copies a table's typed-cell annotations, row by row, so a
// built Table never shares them with its builder. A nil input stays nil.
func cloneCells(cells [][]Cell) [][]Cell {
	if cells == nil {
		return nil
	}

	cloned := make([][]Cell, 0, len(cells))
	for _, row := range cells {
		cloned = append(cloned, slices.Clone(row))
	}

	return cloned
}

// appendTextRow adds a plain-text row, keeping the typed-cell annotations
// aligned with Rows when the table already carries any.
func (d *Table) appendTextRow(row []string) {
	if d.cells != nil {
		d.cells = append(d.cells, nil)
	}

	d.Rows = append(d.Rows, row)
}
