package output

import "slices"

// TableBuilder is the CQRS write-side builder for tabular data.
// It provides a fluent construction API, then copies the result
// into a *Table via Build(). The returned Table is a defensive copy —
// further mutations to the builder do not affect previously built Tables.
// Note: *Table has exported fields; callers SHOULD treat it as read-only
// after Build(), but Go does not enforce this at the type level.
//
// Usage:
//
//	t := NewTableBuilder().
//	    SetHeaders("Name", "Status").
//	    AddRow("Compile", "done").
//	    AddRow("Test", "done").
//	    SetFooter("Total", "2 tasks").
//	    Build()
//
// AddRowCells adds a row whose cells carry values for the data formats
// (see [Table.AddRowCells]).
type TableBuilder struct {
	headers []string
	rows    [][]string
	// cells annotates rows with typed cells; nil until the first
	// AddRowCells call, then entry i belongs to rows[i].
	cells  [][]Cell
	footer []string
}

// NewTableBuilder creates a new TableBuilder.
func NewTableBuilder() *TableBuilder {
	return &TableBuilder{
		rows: make([][]string, 0),
	}
}

// SetHeaders sets the column headers.
func (b *TableBuilder) SetHeaders(headers ...string) *TableBuilder {
	b.headers = headers
	return b
}

// AddRow appends a data row.
func (b *TableBuilder) AddRow(row ...string) *TableBuilder {
	b.appendTextRows(1)
	b.rows = append(b.rows, row)

	return b
}

// AddRows appends multiple data rows.
func (b *TableBuilder) AddRows(rows ...[]string) *TableBuilder {
	b.appendTextRows(len(rows))
	b.rows = append(b.rows, rows...)

	return b
}

// AddRowCells appends a row of typed cells. The row's text form feeds the
// tabular formats while the data formats emit each cell's value, so a
// NumberCell stays a number in JSON, YAML, TOML, and JSONL.
func (b *TableBuilder) AddRowCells(cells ...Cell) *TableBuilder {
	if b.cells == nil {
		b.cells = make([][]Cell, len(b.rows))
	}

	b.cells = append(b.cells, cells)
	b.rows = append(b.rows, cellTexts(cells))

	return b
}

// appendTextRows keeps the typed-cell annotations aligned with rows when
// the builder already carries any.
func (b *TableBuilder) appendTextRows(count int) {
	if b.cells != nil {
		b.cells = append(b.cells, make([][]Cell, count)...)
	}
}

// SetFooter sets the footer row.
func (b *TableBuilder) SetFooter(footer ...string) *TableBuilder {
	b.footer = footer
	return b
}

// Build returns a defensive copy of the builder's data as a *Table.
// The returned slices are copied — further mutations to the builder do
// not affect previously built Tables. Callers SHOULD treat the result
// as read-only, though Go does not enforce immutability on *Table.
func (b *TableBuilder) Build() *Table {
	headers := slices.Clone(b.headers)

	rows := make([][]string, 0, len(b.rows))
	for _, row := range b.rows {
		rows = append(rows, slices.Clone(row))
	}

	var footer []string
	if len(b.footer) > 0 {
		footer = slices.Clone(b.footer)
	}

	var cells [][]Cell
	if b.cells != nil {
		cells = make([][]Cell, len(b.cells))
		for i, row := range b.cells {
			cells[i] = slices.Clone(row)
		}
	}

	return &Table{
		Headers: headers,
		Rows:    rows,
		Footer:  footer,
		cells:   cells,
	}
}
