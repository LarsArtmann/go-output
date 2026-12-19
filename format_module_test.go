package output

import (
	"slices"
	"strings"
	"testing"
)

func TestActivatingModule(t *testing.T) {
	t.Parallel()

	t.Run("every built-in format names a sub-module", func(t *testing.T) {
		t.Parallel()

		for _, format := range AllFormats {
			importPath, ok := ActivatingModule(format)
			if !ok {
				t.Errorf("ActivatingModule(%q) reported no module", format)
				continue
			}

			if !strings.HasPrefix(importPath, modulePath+"/") || importPath == modulePath {
				t.Errorf(
					"ActivatingModule(%q) = %q, want a sub-module import path below %q",
					format,
					importPath,
					modulePath,
				)
			}
		}
	})

	t.Run("custom format is unknown", func(t *testing.T) {
		t.Parallel()

		importPath, ok := ActivatingModule(Format("custom"))
		if ok || importPath != "" {
			t.Errorf("ActivatingModule(custom) = (%q, %v), want (\"\", false)", importPath, ok)
		}
	})
}

// The activation hint is only honest if root really registers nothing: a
// root-only binary must find no renderer for any built-in format.
func TestRootRegistersNoBuiltInFormat(t *testing.T) {
	t.Parallel()

	for _, registered := range [][]Format{RegisteredTableMarshalFormats(), RegisteredUnknownFormats()} {
		for _, format := range registered {
			if slices.Contains(AllFormats, format) {
				t.Errorf("root registered built-in format %q itself; sub-modules own registration", format)
			}
		}
	}
}

func TestUnsupportedFormatError_Messages(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  error
		want string
	}{
		{
			name: "unimported format names its module",
			err:  &UnsupportedFormatError{Format: FormatJSON},
			want: `render table data: format "json" is not activated: import "github.com/larsartmann/go-output/serialization" to register its renderer`,
		},
		{
			name: "unknown data names its module too",
			err:  &UnsupportedFormatError{Format: FormatYAML, unknownData: true},
			want: `render data: format "yaml" is not activated: import "github.com/larsartmann/go-output/serialization" to register its renderer`,
		},
		{
			name: "table-only format cannot render arbitrary data",
			err:  &UnsupportedFormatError{Format: FormatCSV, unknownData: true},
			want: `render data: format "csv" does not render arbitrary data; build a Table and call RenderTable`,
		},
		{
			name: "custom format has no hint",
			err:  &UnsupportedFormatError{Format: Format("custom")},
			want: `render table data: format "custom" is not supported: no renderer is registered`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.err.Error(); got != tt.want {
				t.Errorf("Error() =\n%s\nwant\n%s", got, tt.want)
			}
		})
	}
}

func TestRenderTable_UnimportedFormatNamesItsModule(t *testing.T) {
	t.Parallel()

	err := RenderTable(NewTable([]string{"A"}), FormatJSON, RenderOptions{Writer: &strings.Builder{}})
	if err == nil {
		t.Fatal("RenderTable with no serialization import must fail")
	}

	if !strings.Contains(err.Error(), `import "github.com/larsartmann/go-output/serialization"`) {
		t.Errorf("error must name the activating import, got: %v", err)
	}
}
