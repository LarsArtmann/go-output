package nom

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"
)

// TestLayered_DoubleDigitLayerAlignment pins the separator/header column
// alignment when the layer count reaches double digits: the "Layer 10"
// label is wider than the fixed column, so both the header row and the
// separator row must grow to the same rune width or the ┼ lands under
// text instead of the column edge.
func TestLayered_DoubleDigitLayerAlignment(t *testing.T) {
	dt := NewDependencyTree()
	dt.SetRenderMode(RenderModeLayered)

	var ids []ActivityID
	for i := 0; i < 11; i++ {
		id := ActivityID(fmt.Sprintf("n%d", i))
		var deps []ActivityID
		if len(ids) > 0 {
			deps = append(deps, ids[len(ids)-1])
		}
		_ = dt.AddActivity(id, deps)
		ids = append(ids, id)
	}

	if err := dt.Build(); err != nil {
		t.Fatalf("Build failed: %v", err)
	}

	snapshots := make(map[ActivityID]ActivitySnapshot, len(ids))
	for _, id := range ids {
		snapshots[id] = ActivitySnapshot{Kind: ActivityKindTask, Label: string(id), Status: ActivityStatusPending}
	}

	out := dt.RenderWithSnapshots(snapshots, 0, 0)
	if !strings.Contains(out, "Layer 10") {
		t.Fatalf("11-node chain should render Layer 10, got:\n%s", out)
	}

	headerCol, separatorCol := -1, -1
	for _, line := range strings.Split(out, "\n") {
		if idx := strings.Index(line, "│"); idx >= 0 {
			headerCol = utf8.RuneCountInString(line[:idx])
		}

		if idx := strings.Index(line, "┼"); idx >= 0 {
			separatorCol = utf8.RuneCountInString(line[:idx])
			if headerCol >= 0 && headerCol != separatorCol {
				t.Fatalf("separator ┼ (col %d) not under the header column (col %d):\n%s", separatorCol, headerCol, line)
			}
		}
	}

	if separatorCol < 0 {
		t.Fatal("no separator row rendered")
	}
}
