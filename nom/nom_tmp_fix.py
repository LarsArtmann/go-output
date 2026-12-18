PYEOF
rm nom_tmp_fix.py; python3 - << 'PYEOF'
src = open('nom/tree_render_layered_wide_test.go').read()
src = src.replace('''	var headerCol, separatorCol = -1, -1
	for _, line := range strings.Split(out, "\\n") {
		if strings.Contains(line, "│") {
			headerCol = strings.Index(line, "│")
		}

		if strings.Contains(line, "┼") {
			separatorCol = strings.Index(line, "┼")
			if headerCol >= 0 && headerCol != separatorCol {
				headerRunes := utf8.RuneCountInString([]byte(line[:0]))
				_ = headerRunes
			}
		}
	}''', '''	headerCol, separatorCol := -1, -1
	for _, line := range strings.Split(out, "\\n") {
		if strings.Contains(line, "│") {
			headerCol = utf8.RuneCountInString(line[:strings.Index(line, "│")])
		}

		if strings.Contains(line, "┼") {
			separatorCol = utf8.RuneCountInString(line[:strings.Index(line, "┼")])
			if headerCol >= 0 && headerCol != separatorCol {
				t.Fatalf("separator ┼ (col %d) not under the header column (col %d):\\n%s", separatorCol, headerCol, line)
			}
		}
	}''')
src = src.replace('import (\n\t"fmt"\n\t"strings"\n\t"testing"\n)', 'import (\n\t"fmt"\n\t"strings"\n\t"testing"\n\t"unicode/utf8"\n)')
open('nom/tree_render_layered_wide_test.go','w').write(src)
PYEOF
cd nom && GOEXPERIMENT=jsonv2 GOWORK=off go test -run TestLayered_DoubleDigit ./... 2>&1 | tail -1
