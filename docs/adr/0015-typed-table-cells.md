# ADR 0015: Typed Table Cells

Date: 2026-12-18
Status: Accepted. The v0.x scope is implemented (2026-12-18, unreleased; see Implementation notes). The v1 scope (`Table.Rows` becomes `[][]Cell`) stays deferred until the owner opens the v1 API conversation.
Related: ADR 002 (shape matrix), ADR 004 (footer row), ADR 013 (error system), ADR 014 (API stability tiers)
Issue: [#15 — Proposal: typed table cells so numeric columns survive JSON/YAML/CSV rendering](https://github.com/LarsArtmann/go-output/issues/15)

## Context

`Table.Rows` is `[][]string` (tabledata.go), so every value a caller puts
into a table is stringified at build time. JSON/YAML/TOML/JSONL therefore
emit `"ACTIVE": "1"` instead of `"ACTIVE": 1`. Two consumers hit this
independently (indexer's docs-stats; anything rendering counters), and
jq-style downstream tooling re-parses numbers from strings — the exact
data loss the multi-format renderer exists to avoid.

## Domain analysis

A table cell, in the domain, is **a value plus its human rendering**. The
two are not independent concerns: the text form is derived from the value,
not chosen beside it. The natural model is a small sum type:

```go
// Cell is one table cell: a text, a number, or a flag/value pair.
// Constructors keep impossible states unrepresentable — a Cell always
// carries exactly one value.
type Cell struct {
    text   string
    number float64
    kind   cellKind
}

func TextCell(s string) Cell
func NumberCell(f float64) Cell

func (c Cell) String() string // the human/tabular form
func (c Cell) Value() any     // the native form for data formats
```

Per-format renderers then do the right thing by construction:

| Format                 | Rendering                                    |
| ---------------------- | -------------------------------------------- |
| JSON/YAML/TOML/JSONL   | `Value()` — numbers emit natively            |
| CSV/TSV/Markdown/ASCII | `String()` — the text form                   |
| graph formats          | `String()` (labels), numerics for axes later |

## Rejected alternatives

1. **`AddRowValues([]any)`** — an `any`-typed API re-invites the bug: a
   caller can pass a pre-stringified number and nothing catches it, and
   the renderer needs a runtime type switch with no exhaustiveness
   guarantee. This is the escape hatch that made the current model.
2. **Schema/column typing at the header level** — column-major typing
   (`Column{Name, Type}`) fits databases, not a render-side table: cells
   arrive per-row from heterogeneous sources, and a column type forces a
   whole-table validation pass the builder model deliberately avoids.
   Per-cell values keep the builder additive and locally checkable.
3. **A parallel `[][]Cell` beside `[][]string`** — two sources of truth
   for one row; every writer must keep them in sync. Split brain by
   construction.

## Decision

The typed-cell model above is the right target, and it lands as **part of
the v1 API conversation, not before it**: replacing `Table.Rows`
`[][]string` with `[][]Cell` is a breaking change to the most widely
consumed type in the library, and ADR 014's stability tiers put exactly
this class of change behind the v1 boundary. Two concrete consequences:

1. **Now (v0.x):** `TableBuilder` gains `AddRowCells(cells ...Cell)` and
   `Table` gains `AddRowCells([]Cell)` plus `AddRowCellsChecked([]Cell)`, all
   backed by an internal `cells [][]Cell` that is nil while every row is
   text — so the common all-text path stays allocation-free and every
   existing renderer is untouched. The `AddRow([]string)` path remains
   canonical.
2. **v1 (deferred):** `Table.Rows` becomes `[][]Cell`; `AddRow` takes
   `[]Cell` with a convenience `AddRowText(...string)`; all renderers
   switch on `Cell.Kind` at one shared helper. This is queued behind the
   owner's decision on when the v1 API conversation happens — releases
   stay on v0 until then.

## Implementation notes (2026-12-18)

The v0.x scope shipped with these concrete shapes:

- `output.TextCell(s string)` and `output.NumberCell(f float64)` in `cell.go`;
  the zero `Cell` is the empty text cell. `NumberCell.String()` is the
  shortest decimal form that round-trips (`strconv.FormatFloat(f, 'f', -1,
  64)`), `Value()` returns the `float64`.
- `Table.AddRowCells`, `Table.AddRowCellsChecked` (same `ErrColumnMismatch` as
  `AddRowChecked`), `TableBuilder.AddRowCells(...Cell)` (variadic, matching
  `AddRow`), `Table.HasTypedCells()` and `Table.ToValueMapSlice()` in
  `table_cells.go`.
- One fork in `serialization/table_rows.go`: `tableRows(data)` returns the
  value maps when `HasTypedCells()` is true and the string maps otherwise.

Rejected alternative 3 called a parallel `[][]Cell` a split brain by
construction. The implementation avoids that with one rule: **`Rows` is the
only source of truth, and a typed cell applies only while its `String()`
still equals the string sitting in `Rows`.** `cells` is therefore a derived
annotation, never a second copy: `AddRow`, `AddRowChecked` and
`TableStore.AddRow` keep it index-aligned, and anything written to the public
`Rows` field after the fact (an edited cell, a row appended by hand, a
truncation) makes the stale annotation fall back to text instead of
overriding what the caller sees.

Proof, all in the test suite: the four CQRS goldens for typed tables pin the
number encoding per format, the all-text goldens are byte-identical to
before the change, `TestTypedCells_TextCellsRenderLikeAddRow` shows a row of
text cells is an ordinary row, and `integration/typed_cells_test.go` renders
all twelve non-data formats against a text twin and requires identical
output.

## Consequences

- Consumers on the string path keep byte-identical output (verified by the
  golden files, which must not change for all-text tables).
- The indexer docs-stats case can opt in per-table via `AddRowCells`.
- The v1 migration is mechanical once scheduled: `Cell.String()` already
  encodes today's rendering.
