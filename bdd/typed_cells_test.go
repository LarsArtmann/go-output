package bdd_test

import (
	"github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"

	"github.com/larsartmann/go-output"
)

// Specs for typed cells: a number stays a number for the data formats while
// every format people read shows its text form.
var _ = ginkgo.Describe("a CLI developer keeping numbers numeric across formats", func() {
	var data *output.Table

	ginkgo.BeforeEach(func() {
		data = output.NewTable([]string{"Step", "Seconds"})
		data.AddRowCells([]output.Cell{output.TextCell("Fetch"), output.NumberCell(0.5)})
		data.AddRow([]string{"Build", "2.1"})
	})

	ginkgo.Describe("rendering the table for people", func() {
		ginkgo.It("shows a typed cell as its text form in CSV", func() {
			out := mustRender(data, output.FormatCSV)

			gomega.Expect(out).To(gomega.ContainSubstring("Step,Seconds\nFetch,0.5\nBuild,2.1\n"))
		})

		ginkgo.It("shows a typed cell as its text form in Markdown", func() {
			out := mustRender(data, output.FormatMarkdown)

			gomega.Expect(out).To(gomega.ContainSubstring("Fetch"))
			gomega.Expect(out).To(gomega.ContainSubstring("0.5"))
		})
	})

	ginkgo.Describe("rendering the table for machines", func() {
		ginkgo.DescribeTable("emits a typed cell as a number and a text cell as a string",
			func(format output.Format, number, text string) {
				out := mustRender(data, format)

				gomega.Expect(out).To(gomega.ContainSubstring(number))
				gomega.Expect(out).To(gomega.ContainSubstring(text))
			},
			ginkgo.Entry("in JSON", output.FormatJSON, `"Seconds": 0.5`, `"Seconds": "2.1"`),
			ginkgo.Entry("in YAML", output.FormatYAML, `Seconds: 0.5`, `Seconds: "2.1"`),
			ginkgo.Entry("in TOML", output.FormatTOML, `Seconds = 0.5`, `Seconds = '2.1'`),
			ginkgo.Entry("in JSON Lines", output.FormatJSONL, `{"Seconds":0.5,`, `{"Seconds":"2.1",`),
		)
	})

	ginkgo.Describe("editing a row after it was added", func() {
		ginkgo.It("renders the edited text instead of the stale number", func() {
			data.Rows[0][1] = "half"

			out := mustRender(data, output.FormatJSON)

			gomega.Expect(out).To(gomega.ContainSubstring(`"Seconds": "half"`))
			gomega.Expect(out).NotTo(gomega.ContainSubstring(`"Seconds": 0.5`))
		})
	})
})
