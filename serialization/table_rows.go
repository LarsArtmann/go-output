package serialization

import "github.com/larsartmann/go-output"

// tableRows returns the row maps a data format marshals: the value maps when
// the table carries typed cells (so a NumberCell stays a number), the string
// maps of ToMapSlice otherwise. Both marshal identically for an all-text
// table, whose output therefore stays byte-for-byte what it always was.
func tableRows(data *output.Table) any {
	if data.HasTypedCells() {
		return data.ToValueMapSlice()
	}

	return data.ToMapSlice()
}
