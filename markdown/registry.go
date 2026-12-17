package markdown

import (
	"fmt"
	"io"

	"github.com/larsartmann/go-output"
)

//nolint:gochecknoinits // Self-registers the Markdown Table renderer, mirroring table/.
func init() {
	output.RegisterTableMarshaler(output.FormatMarkdown, renderMarkdownTable)
}

// renderMarkdownTable renders Table as a Markdown table to w.
// It honors RenderOptions.Title (document title + row count header), ColorMode,
// and per-column Alignments.
func renderMarkdownTable(w io.Writer, data *output.Table, opts output.RenderOptions) error {
	if opts.Title != "" {
		_, err := fmt.Fprintf(w, "# %s\n\n", opts.Title)
		if err != nil {
			return fmt.Errorf("write markdown title: %w", err)
		}

		_, err = fmt.Fprintf(w, "%d rows\n\n", data.RowCount())
		if err != nil {
			return fmt.Errorf("write markdown row count: %w", err)
		}
	}

	mdTable := NewMarkdownTableFromTable(data)
	mdTable.SetColorMode(opts.ColorMode)
	applyAlignments(mdTable, opts.Alignments)

	out, err := mdTable.Render()
	if err != nil {
		return fmt.Errorf("render markdown: %w", err)
	}

	return output.WriteRenderedRaw(w, "markdown", out)
}

// applyAlignments loops a root-level per-column alignment slice into the
// markdown table's SetAlign. SetAlign ignores out-of-range columns, so a
// longer slice than the table has columns is safe; nil is a no-op.
func applyAlignments(mdTable *MarkdownTable, alignments []output.Alignment) {
	for col, alignment := range alignments {
		mdTable.SetAlign(col, alignment)
	}
}
