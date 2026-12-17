package serialization

import (
	"bytes"
	"strings"
	"testing"

	"github.com/larsartmann/go-output"
)

func TestRenderTable_NilAndError(t *testing.T) {
	t.Parallel()

	formats := []struct {
		name   string
		format output.Format
	}{
		{"JSONL", output.FormatJSONL},
		{"YAML", output.FormatYAML},
		{"TOML", output.FormatTOML},
	}

	t.Run("nil data produces empty output", func(t *testing.T) {
		t.Parallel()

		for _, f := range formats {
			t.Run(f.name, func(t *testing.T) {
				t.Parallel()

				var buf bytes.Buffer

				err := output.RenderTable(nil, f.format, output.RenderOptions{Writer: &buf})
				if err != nil {
					t.Fatalf("RenderTable %s nil: %v", f.name, err)
				}

				if buf.Len() > 0 {
					t.Errorf("expected empty output for nil data, got %q", buf.String())
				}
			})
		}
	})

	t.Run("writer error propagates", func(t *testing.T) {
		t.Parallel()

		for _, f := range formats {
			t.Run(f.name, func(t *testing.T) {
				t.Parallel()

				data := output.NewTable([]string{"Name"})
				data.AddRow([]string{"Alice"})

				err := output.RenderTable(data, f.format, output.RenderOptions{Writer: &errorWriter{}})
				if err == nil {
					t.Fatal("expected error from errorWriter")
				}
			})
		}
	})
}

func TestRenderJSONLTable(t *testing.T) {
	t.Parallel()

	data := output.NewTable([]string{"Name", "Age"})
	data.AddRow([]string{"Alice", "30"})
	data.AddRow([]string{"Bob", "25"})

	var buf bytes.Buffer

	err := output.RenderTable(data, output.FormatJSONL, output.RenderOptions{Writer: &buf})
	if err != nil {
		t.Fatalf("RenderTable jsonl: %v", err)
	}

	out := buf.String()
	assertContains(t, out, `"Name":"Alice"`, "jsonl output")
	assertContains(t, out, `"Name":"Bob"`, "jsonl output")

	lines := strings.Count(out, "\n")
	if lines != 2 {
		t.Errorf("expected 2 JSONL lines, got %d", lines)
	}
}

func TestRenderYAMLTable(t *testing.T) {
	t.Parallel()

	data := output.NewTable([]string{"Name", "Age"})
	data.AddRow([]string{"Alice", "30"})

	var buf bytes.Buffer

	err := output.RenderTable(data, output.FormatYAML, output.RenderOptions{Writer: &buf})
	if err != nil {
		t.Fatalf("RenderTable yaml: %v", err)
	}

	out := buf.String()
	assertContains(t, out, "Name: Alice", "yaml output")
	assertContains(t, out, "Age: \"30\"", "yaml output")
}

func TestRenderTOMLTable(t *testing.T) {
	t.Parallel()

	data := output.NewTable([]string{"Name", "Age"})
	data.AddRow([]string{"Alice", "30"})

	var buf bytes.Buffer

	err := output.RenderTable(data, output.FormatTOML, output.RenderOptions{Writer: &buf})
	if err != nil {
		t.Fatalf("RenderTable toml: %v", err)
	}

	out := buf.String()
	assertContains(t, out, "Name", "toml output")
	assertContains(t, out, "Alice", "toml output")
}

func TestRenderUnknown_JSON(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer

	err := output.RenderUnknown(map[string]int{"a": 1}, output.FormatJSON, output.RenderOptions{Writer: &buf})
	if err != nil {
		t.Fatalf("RenderUnknown json: %v", err)
	}

	out := buf.String()
	assertContains(t, out, `"a": 1`, "json output")
}

func TestRenderUnknown_YAML(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer

	err := output.RenderUnknown(
		map[string]string{"name": "Alice"},
		output.FormatYAML,
		output.RenderOptions{Writer: &buf},
	)
	if err != nil {
		t.Fatalf("RenderUnknown yaml: %v", err)
	}

	out := buf.String()
	assertContains(t, out, "name: Alice", "yaml output")
}

func TestRenderUnknown_TOML(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer

	err := output.RenderUnknown(
		map[string]string{"name": "Alice"},
		output.FormatTOML,
		output.RenderOptions{Writer: &buf},
	)
	if err != nil {
		t.Fatalf("RenderUnknown toml: %v", err)
	}

	out := buf.String()
	assertContains(t, out, "name", "toml output")
}

func TestRenderUnknown_JSONL(t *testing.T) {
	t.Parallel()

	t.Run("slice renders one line per element", func(t *testing.T) {
		t.Parallel()

		var buf bytes.Buffer

		rows := []map[string]string{{"name": "Alice"}, {"name": "Bob"}}

		err := output.RenderUnknown(rows, output.FormatJSONL, output.RenderOptions{Writer: &buf})
		if err != nil {
			t.Fatalf("RenderUnknown jsonl: %v", err)
		}

		out := buf.String()
		lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")

		if len(lines) != 2 {
			t.Fatalf("want 2 lines, got %d:\n%s", len(lines), out)
		}

		if !strings.Contains(out, `"name":"Alice"`) || !strings.Contains(out, `"name":"Bob"`) {
			t.Errorf("lines missing row content:\n%s", out)
		}

		if strings.Contains(out, "  ") {
			t.Errorf("jsonl must not be indented:\n%s", out)
		}
	})

	t.Run("non-slice renders a single line", func(t *testing.T) {
		t.Parallel()

		var buf bytes.Buffer

		err := output.RenderUnknown(map[string]int{"a": 1}, output.FormatJSONL, output.RenderOptions{Writer: &buf})
		if err != nil {
			t.Fatalf("RenderUnknown jsonl: %v", err)
		}

		if want := "{\"a\":1}\n"; buf.String() != want {
			t.Errorf("want %q, got %q", want, buf.String())
		}
	})

	t.Run("empty slice renders no lines", func(t *testing.T) {
		t.Parallel()

		var buf bytes.Buffer

		err := output.RenderUnknown([]map[string]string{}, output.FormatJSONL, output.RenderOptions{Writer: &buf})
		if err != nil {
			t.Fatalf("RenderUnknown jsonl: %v", err)
		}

		if buf.String() != "" {
			t.Errorf("want empty output, got %q", buf.String())
		}
	})
}

func TestRenderUnknown_UnsupportedFormat(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer

	err := output.RenderUnknown("data", output.FormatCSV, output.RenderOptions{Writer: &buf})
	if err == nil {
		t.Fatal("expected UnsupportedFormatError")
	}
}

func TestRenderUnknown_DefaultWriter(t *testing.T) {
	t.Parallel()

	// Verify that an explicit empty writer is used as-is; RenderUnknown
	// itself falls back to os.Stdout if Writer is nil, but the path under
	// test reaches the registered marshaler which always uses opts.Writer.
	var buf bytes.Buffer

	err := output.RenderUnknown("x", output.FormatJSON, output.RenderOptions{Writer: &buf})
	if err != nil {
		t.Fatalf("RenderUnknown with explicit writer: %v", err)
	}

	if buf.Len() == 0 {
		t.Error("expected non-empty output")
	}
}
