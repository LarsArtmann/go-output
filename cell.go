package output

import "strconv"

// Cell is one table cell: a value plus the text form every tabular format
// shows for it. Data formats (JSON, YAML, TOML, JSONL) emit the value, so a
// number stays a number instead of becoming the string the tabular formats
// display.
//
// A Cell always carries exactly one value; the unexported fields keep any
// other state unrepresentable. The zero value is an empty text cell.
type Cell struct {
	text   string
	number float64
	kind   cellKind
}

// cellKind selects which of a Cell's fields carries its value.
type cellKind uint8

const (
	cellText cellKind = iota
	cellNumber
)

// TextCell wraps s as a cell that every format renders as that string.
func TextCell(s string) Cell {
	return Cell{text: s, kind: cellText}
}

// NumberCell wraps f as a numeric cell. Data formats emit f as a number;
// tabular formats show its shortest decimal form ("1", "1.5", "0.25").
func NumberCell(f float64) Cell {
	return Cell{text: strconv.FormatFloat(f, 'f', -1, 64), number: f, kind: cellNumber}
}

// String returns the cell's text form, the one tabular formats render.
func (c Cell) String() string {
	return c.text
}

// Value returns the cell's native form for data formats: the float64 of a
// number cell, the string of a text cell.
func (c Cell) Value() any {
	if c.kind == cellNumber {
		return c.number
	}

	return c.text
}

// IsNumber reports whether the cell carries a number.
func (c Cell) IsNumber() bool {
	return c.kind == cellNumber
}

// cellTexts projects cells to the text forms tabular formats render.
func cellTexts(cells []Cell) []string {
	texts := make([]string, 0, len(cells))

	for _, cell := range cells {
		texts = append(texts, cell.String())
	}

	return texts
}
