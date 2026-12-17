package output

import "testing"

func TestAlignment_String(t *testing.T) {
	t.Parallel()

	cases := []struct {
		alignment Alignment
		want      string
	}{
		{AlignLeft, "left"},
		{AlignRight, "right"},
		{AlignCenter, "center"},
		{Alignment(42), "Alignment(42)"},
	}

	for _, tc := range cases {
		if got := tc.alignment.String(); got != tc.want {
			t.Errorf("Alignment(%d).String() = %q, want %q", int(tc.alignment), got, tc.want)
		}
	}
}

func TestAlignment_IsValid(t *testing.T) {
	t.Parallel()

	for _, valid := range AllAlignments {
		if !valid.IsValid() {
			t.Errorf("%s should be valid", valid)
		}
	}

	if Alignment(7).IsValid() {
		t.Error("Alignment(7) should be invalid")
	}
}

func TestInvalidAlignmentError_Message(t *testing.T) {
	t.Parallel()

	err := &InvalidAlignmentError{Value: 9, Allowed: AllAlignments}

	want := "invalid alignment: 9 (allowed: left, right, center)"

	if err.Error() != want {
		t.Errorf("Error() = %q, want %q", err.Error(), want)
	}

	minimal := &InvalidAlignmentError{Value: 9}

	if minimal.Error() != "invalid alignment: 9" {
		t.Errorf("minimal Error() = %q", minimal.Error())
	}
}

func TestRenderOptions_AlignmentsNilIsZero(t *testing.T) {
	t.Parallel()

	opts := RenderOptions{}
	if opts.Alignments != nil {
		t.Errorf("zero RenderOptions should carry nil Alignments, got %v", opts.Alignments)
	}
}
