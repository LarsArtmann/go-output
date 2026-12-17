package integration

import (
	"bytes"
	"strings"
	"testing"

	output "github.com/larsartmann/go-output"
	"github.com/larsartmann/go-output/markdown"
	"github.com/larsartmann/go-output/table"
)

// RenderOptions.Alignments must flow through registry dispatch into the
// markdown separator markers and the terminal table's cell alignment.
func TestRenderTable_Alignments_Markdown(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer

	data := renderTableFixture()

	err := output.RenderTable(data, output.FormatMarkdown, output.RenderOptions{
		Writer:     &buf,
		Alignments: []output.Alignment{output.AlignLeft, output.AlignRight, output.AlignCenter},
	})
	if err != nil {
		t.Fatalf("RenderTable markdown: %v", err)
	}

	out := buf.String()

	separator := ""

	for line := range strings.SplitSeq(out, "\n") {
		if strings.Contains(line, "---") && strings.HasPrefix(line, "|") {
			separator = line

			break
		}
	}

	if separator == "" {
		t.Fatalf("no separator line found in:\n%s", out)
	}

	if !strings.Contains(separator, "--:|") {
		t.Errorf("markdown separator missing right-align marker for column 2:\n%s", separator)
	}

	cells := strings.Split(strings.Trim(separator, "|"), "|")

	if len(cells) != 3 {
		t.Fatalf("separator has %d cells, want 3:\n%s", len(cells), separator)
	}

	center := cells[2]

	if !strings.HasPrefix(center, ":") || !strings.HasSuffix(center, ":") {
		t.Errorf("column 3 separator %q missing center-align colons:\n%s", center, separator)
	}
}

func TestRenderTable_Alignments_Table(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer

	data := output.NewTable([]string{"Name", "Count"})
	data.AddRow([]string{"files", "1200"})

	err := output.RenderTable(data, output.FormatTable, output.RenderOptions{
		Writer:     &buf,
		Alignments: []output.Alignment{output.AlignLeft, output.AlignRight},
	})
	if err != nil {
		t.Fatalf("RenderTable table: %v", err)
	}

	out := buf.String()

	rowLine := ""

	for line := range strings.SplitSeq(out, "\n") {
		if strings.Contains(line, "files") && strings.Contains(line, "1200") {
			rowLine = line

			break
		}
	}

	if rowLine == "" {
		t.Fatalf("no data row found in:\n%s", out)
	}

	// Right alignment pads the shorter cell on the LEFT: the digits sit
	// against the trailing pad-space + border, not against the leading one.
	if !strings.Contains(rowLine, "1200 │") {
		t.Errorf("right-aligned number should sit flush against the right border:\n%s", rowLine)
	}

	if strings.Contains(rowLine, "│ 1200") {
		t.Errorf("right-aligned number must not hug the left border:\n%s", rowLine)
	}
}

func TestRenderTable_Alignments_NilIsUnchanged(t *testing.T) {
	t.Parallel()

	var baseline, opted bytes.Buffer

	data := renderTableFixture()

	err := output.RenderTable(data, output.FormatMarkdown, output.RenderOptions{Writer: &baseline})
	if err != nil {
		t.Fatalf("RenderTable markdown: %v", err)
	}

	err = output.RenderTable(data, output.FormatMarkdown, output.RenderOptions{
		Writer:     &opted,
		Alignments: []output.Alignment{output.AlignLeft, output.AlignLeft, output.AlignLeft},
	})
	if err != nil {
		t.Fatalf("RenderTable markdown: %v", err)
	}

	if baseline.String() != opted.String() {
		t.Errorf("explicit all-left Alignments changed output:\nbaseline:\n%s\nopted:\n%s",
			baseline.String(), opted.String())
	}
}

func TestMarkdownCQRS_WriteWithAlignments(t *testing.T) {
	t.Parallel()

	data := renderTableFixture()

	out, err := markdown.Render(data, markdown.WithAlignments([]output.Alignment{output.AlignLeft, output.AlignRight}))
	if err != nil {
		t.Fatalf("markdown.Render: %v", err)
	}

	if !strings.Contains(out, "--:|") {
		t.Errorf("CQRS markdown output missing right-align marker:\n%s", out)
	}
}

func TestTableOption_WithAlignments(t *testing.T) {
	t.Parallel()

	data := output.NewTable([]string{"Name", "Count"})
	data.AddRow([]string{"files", "7"})

	tbl := table.FromTable(data, table.WithAlignments([]output.Alignment{output.AlignLeft, output.AlignRight}))

	out, err := tbl.Render()
	if err != nil {
		t.Fatalf("table.Render: %v", err)
	}

	if !strings.Contains(out, "7 │") {
		t.Errorf("right-aligned cell should hug the right border:\n%s", out)
	}
}
