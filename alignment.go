package output

import (
	"fmt"
	"slices"
	"strconv"
)

// Alignment controls how a table column aligns its cell content.
type Alignment int

// Column alignments. The zero value is AlignLeft, matching every renderer's
// historical default, so a nil or partial Alignments slice never changes
// output for columns it does not name.
const (
	AlignLeft Alignment = iota
	AlignRight
	AlignCenter
)

// AllAlignments contains all valid alignment values.
//
//nolint:gochecknoglobals // Global variable used for value iteration.
var AllAlignments = []Alignment{
	AlignLeft,
	AlignRight,
	AlignCenter,
}

// String returns the human-readable alignment name.
func (a Alignment) String() string {
	switch a {
	case AlignLeft:
		return "left"
	case AlignRight:
		return "right"
	case AlignCenter:
		return "center"
	default:
		return fmt.Sprintf("Alignment(%d)", int(a))
	}
}

// IsValid reports whether the alignment is one of the defined constants.
func (a Alignment) IsValid() bool {
	return slices.Contains(AllAlignments, a)
}

// InvalidAlignmentError is returned when an invalid alignment is provided.
type InvalidAlignmentError struct {
	Value   int
	Allowed []Alignment
}

// Error returns a descriptive error message for the invalid alignment.
func (e *InvalidAlignmentError) Error() string {
	return EnumErrorMessage("alignment", strconv.Itoa(e.Value), EnumAllowedValues(e.Allowed))
}
