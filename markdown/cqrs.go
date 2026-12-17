package markdown

import (
	"io"

	"github.com/larsartmann/go-output"
)

// Option configures Markdown table rendering.
type Option func(*Config)

// Config holds Markdown rendering configuration.
type Config struct {
	output.ColorConfig

	// Alignments controls per-column content alignment. Entry i applies to
	// column i; entries beyond the column count are ignored and columns
	// beyond the slice stay left-aligned. nil keeps the default output.
	Alignments []output.Alignment
}

// WithColorMode sets the color output mode.
func WithColorMode(mode output.ColorMode) Option {
	return func(c *Config) { c.ColorMode = mode }
}

// WithAlignments sets per-column content alignment.
func WithAlignments(alignments []output.Alignment) Option {
	return func(c *Config) { c.Alignments = alignments }
}

// Write writes a Table as a Markdown table to the provided writer.
func Write(w io.Writer, data *output.Table, opts ...Option) error {
	cfg := Config{ColorConfig: output.DefaultColorConfig()}
	for _, opt := range opts {
		opt(&cfg)
	}

	m := NewMarkdownTableFromTable(data)
	m.SetColorMode(cfg.ColorMode)
	applyAlignments(m, cfg.Alignments)

	return output.WriteRenderedRawFrom(w, m.Render, "markdown", "markdown")
}

// Render renders a Table as a Markdown string.
func Render(data *output.Table, opts ...Option) (string, error) {
	return output.RenderFromWrite(func(w io.Writer) error {
		return Write(w, data, opts...)
	})
}
