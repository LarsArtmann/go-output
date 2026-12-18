package nom

import (
	"fmt"
	"strings"
	"testing"
)

// TestLayered_DoubleDigitLayerAlignment pins the separator/header column
// alignment when the layer count reaches double digits: the "Layer 10"
// label is wider than the fixed column, so both the header row and the
// separator row must grow to the same width or the ┼ lands under text.
func TestLayered_DoubleDigitLayerAlignment(t *testing.T) {
	dt := NewDependencyTree()
	dt.SetRenderMode(RenderModeLayered)

	prev := ""
	for i := 0; i < 11; i++ {
		id := ActivityID(fmt.Sprintf("n%d", i))
		if prev != "" {
			_ = dt.AddNode(id, fmt.Sprintf("Node %d", i), prev)
		} else {
			_ = dt.AddNode(id, fmt.Sprintf("Node %d", i))
		}
		prev = string(id)
	}

	out := dt.RenderWithSnapshots(map[ActivityID]ActivitySnapshot{}, 0, 0)
	if !strings.Contains(out, "Layer 10") {
		t.Fatalf("11-node chain should render Layer 10, got:\n%s", out)
	}

	var headerCol, separatorCol = -1, -1
	for _, line := range strings.Split(out, "\n") {
		if strings.Contains(line, "│") {
			headerCol = strings.Index(line, "│")
		}

		if strings.Contains(line, "┼") {
			separatorCol = strings.Index(line, "┼")
			if headerCol >= 0 && headerCol != separatorCol {
				t.Fatalf("separator ┼ (col %d) not under the header column (col %d):\n%s", separatorCol, headerCol, line)
			}
		}
	}

	if separatorCol < 0 {
		t.Fatal("no separator row rendered")
	}
}
