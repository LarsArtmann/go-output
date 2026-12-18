# go-output Format Architecture

## Overview

This document describes the extensible format architecture for go-output: **16 output formats** across **3 data shapes**, dispatched through a registry-based core with zero sub-module imports in the root package.

The 16 formats are: `table, json, csv, tsv, markdown, xml, d2, yaml, html, tree, mermaid, dot, jsonl, asciidoc, toml, plantuml`.

> **Scope note.** This document covers the _data-rendering_ axis only. The `nom/` and `tui/` modules are a **separate, orthogonal subsystem** — real-time progress visualization — and are described in [Relationship to nom/ and tui/](#relationship-to-nom-and-tui). They are not formats, do not appear in the shape matrix, share no types with root's `tree` renderer, and do not depend on the root package.

## Data Shapes

Formats are classified by the data shapes they support. Each format may support multiple shapes.

### Shape Capability Matrix

The single source of truth is the `init()` block in [`shape.go`](../shape.go) (root declares the complete matrix), and every sub-module re-registers its own formats' shapes in its `init()` by calling `RegisterFormatShapes` with the same values. `docs_drift_test.go` fails when the two disagree, so the matrix below cannot drift from the code.

| Format   | ShapeTable | ShapeTree | ShapeGraph |
| -------- | :--------: | :-------: | :--------: |
| table    |     Y      |           |            |
| json     |     Y      |     Y     |     Y      |
| csv      |     Y      |           |            |
| tsv      |     Y      |           |            |
| xml      |     Y      |           |            |
| markdown |     Y      |           |            |
| yaml     |     Y      |     Y     |     Y      |
| html     |     Y      |     Y     |            |
| tree     |            |     Y     |            |
| d2       |     Y      |     Y     |     Y      |
| mermaid  |     Y      |     Y     |     Y      |
| dot      |     Y      |     Y     |     Y      |
| jsonl    |     Y      |           |            |
| asciidoc |     Y      |           |            |
| toml     |     Y      |     Y     |     Y      |
| plantuml |     Y      |     Y     |     Y      |

### Querying Capabilities

```go
// Check if a format supports a specific shape
output.FormatJSON.Supports(output.ShapeTable) // true

// Get all shapes a format supports
output.FormatD2.Shapes() // [ShapeTable, ShapeTree, ShapeGraph]

// Get all formats that support a shape (iterates AllFormats order)
output.FormatsForShape(output.ShapeGraph) // [json, d2, yaml, mermaid, dot, toml, plantuml]
```

### Removed pre-shape API

`FormatCategory` and the `IsTableFormat()` / `IsTreeFormat()` / `IsGraphFormat()` / `Category()` methods were deleted; use the Shape API above instead.

## Data Structures

### Table

Unified data structure for all tabular outputs (defined in [`tabledata.go`](../tabledata.go)):

```go
type Table struct {
    Headers []string
    Rows    [][]string
    Footer  []string // optional totals/summary row (ADR 004)
}
```

The optional `Footer` is rendered by **tabular** formats (CSV, TSV, Markdown, HTML, XML, AsciiDoc, Table) and skipped by **data** formats (JSON, YAML, TOML, JSONL) and **non-tabular** formats (Tree, Graph). HTML uses `<tfoot>`, XML uses `<footer>`, Markdown adds a second separator + bold footer inheriting column alignment. `Table.Validate()` checks the footer column count matches the headers.

Helpers: `NewTable`, `AddRow`, `AddRowChecked`, `SetFooter`, `HasFooter`, `Validate`, `ToMapSlice`, `CreateRowEdges`; `NewTableBuilder()` is the fluent write-side builder.

**Typed cells (ADR 0015).** `AddRowCells([]Cell)` and `AddRowCellsChecked([]Cell)` add a row of `TextCell` / `NumberCell` values. `Rows` stays the source of truth and always holds each cell's text form; the data formats read `ToValueMapSlice()` instead of `ToMapSlice()` when `HasTypedCells()` is true, so a number is emitted as a number. Tabular formats never see the difference, and all-text tables render byte-identically to before.

### table.TableProvider

Interface for types that provide tabular data. **Lives in the `table/` sub-module** ([`table/table.go`](../table/table.go)); the root `Table` satisfies it via its `GetHeaders()` / `GetRows()` methods:

```go
// table.TableProvider
type TableProvider interface {
    GetHeaders() []string
    GetRows() [][]string
}
```

`table.FromTable(data TableProvider, opts ...Option)` consumes this. `Table` additionally satisfies the optional `table.FooterProvider` interface via `GetFooter()`.

### TreeNode

Hierarchical data structure for tree outputs (defined in [`treenode.go`](../treenode.go), rendered by the [`tree/`](../tree/) module):

```go
type TreeNode struct {
    ID       TreeNodeID
    Label    TreeNodeLabel
    Children []*TreeNode
    Metadata map[string]string
    parent   *TreeNode // unexported; use Parent()
    depth    int       // unexported; use Depth() (root = 0)
}
```

`NewTreeNode`, `AddChild` (maintains cached depth across subtrees), `Depth()`, and `Parent()` are the construction/access API. IDs and Labels are branded phantom types (see [`ids.go`](../ids.go)).

### GraphNode and GraphEdge

Data structures for graph/diagram outputs (defined in [`graph.go`](../graph.go)):

```go
type GraphNode struct {
    ID       GraphNodeID
    Label    GraphNodeLabel
    Shape    NodeShape
    Style    NodeStyle
    Metadata map[string]string
}

type GraphEdge struct {
    From  GraphNodeID
    To    GraphNodeID
    Label GraphNodeLabel
    Style EdgeStyle
}
```

## Interfaces

All defined in root ([`renderer.go`](../renderer.go), [`treenode.go`](../treenode.go), [`graph.go`](../graph.go), [`streaming.go`](../streaming.go)).

### Renderer

Base interface for all renderers:

```go
type Renderer interface {
    Render() (string, error)
}
```

### TableRenderer

For flat tabular data with SetHeaders/AddRow pattern:

```go
type TableRenderer interface {
    Renderer
    SetHeaders(headers []string)
    AddRow(row []string)
}
```

Note: `MarkdownTable` uses variadic `AddRow(row ...string) *MarkdownTable` and returns self for chaining, so it does not implement `TableRenderer`. Builders (`MarkdownTable`, `table.Table`) expose `AsTableRenderer()` adapters that wrap their fluent APIs behind the void-returning interface.

### TreeRenderer

For hierarchical tree data:

```go
type TreeRenderer interface {
    Renderer
    SetRoot(node *TreeNode)
}
```

### GraphRenderer

For diagram/graph data:

```go
type GraphRenderer interface {
    Renderer
    SetNodes(nodes []GraphNode)
    SetEdges(edges []GraphEdge)
}
```

### StreamingRenderer

For renderers that support streaming output:

```go
type StreamingRenderer interface {
    Renderer
    Stream(w io.Writer) error
}
```

`RendererAsWriter(r)` adapts any `Renderer`, but **collects output before writing** — it does not provide true streaming. Only `markup.StreamingHTMLRenderer` provides genuine streaming behavior.

## Dispatch and Registry Architecture

The root package exposes **function-based dispatch** (no `Create` factory). Two entry points live in [`render_tabledata.go`](../render_tabledata.go):

```go
func RenderTable(data *Table, format Format, opts RenderOptions) error
func RenderUnknown(data any, format Format, opts RenderOptions) error
```

Both pick a writer (default `os.Stdout`), look up a registered marshaler, and return a `*UnsupportedFormatError` when none serves the format. Root registers no built-in format itself: sub-modules register their marshalers in `init()`, so a format is only available if the program imports the sub-module that owns it. The error says exactly that for the built-in formats (`render table data: format "json" is not activated: import "github.com/larsartmann/go-output/serialization" to register its renderer`), and `output.ActivatingModule(format)` answers the same question without an error round-trip. `RenderUnknown` serves arbitrary values (structs, slices, maps); only JSON, YAML, TOML and JSONL register an unknown-data renderer, all from `serialization`. Table-only formats such as CSV answer `RenderUnknown` with an error that points at `RenderTable`.

### RenderOptions

```go
type RenderOptions struct {
    Title      string       // HTML document title
    Writer     io.Writer    // defaults to os.Stdout when nil
    ColorMode  ColorMode    // terminal color control (see below)
    Alignments []Alignment  // per-column alignment for table and markdown (nil = unchanged)
}
```

### Three registries, one generic type

All runtime dispatch is backed by a single generic, thread-safe container — `formatRegistry[T]` in [`registry.go`](../registry.go):

| Registry               | Value type        | Populated by                                                                                       | Queried by                  |
| ---------------------- | ----------------- | -------------------------------------------------------------------------------------------------- | --------------------------- |
| `formatCapabilities`   | `[]Shape`         | root `init()` + each sub-module's `init()`                                                         | `Format.Supports/Shapes`    |
| `tableDataRegistry`    | `TableMarshaler`  | delimited, serialization, markup, markdown, tree, d2, graph, plantuml, table                       | `RenderTable`               |
| `unknownRegistry`      | `UnknownRenderer` | serialization (JSON, YAML, TOML, JSONL)                                                            | `RenderUnknown`             |

`RegisterTableMarshaler`, `RegisterUnknownRenderer`, `RegisterFormatShapes`, and the read-only `RegisteredTableMarshalFormats` / `RegisteredUnknownFormats` helpers form the registration API. A marshaler is a plain function `func(w io.Writer, data *Table, opts RenderOptions) error`, so registry dispatch and the sub-modules' CQRS `WriteXxx` functions are the same code path and produce byte-for-byte identical output.

### ColorMode and alignment

`ColorMode` (auto / always / never) controls ANSI color output and is wired through every terminal renderer: `table.WithColorMode(...)`, `ASCIITreeRenderer.SetColorMode(...)`, `MarkdownTable.SetColorMode(...)`, and `RenderOptions.ColorMode` for `RenderTable` dispatch. `ColorModeAuto` (default) detects the terminal via `golang.org/x/term` and honors `NO_COLOR`, `CI`, `FORCE_COLOR`. `RenderOptions.Alignments` (root's `Alignment` enum: left, right, center) overrides the per-column alignment of the `table` and `markdown` formats during dispatch; a nil slice keeps the output unchanged.

## Composition Shared Across Formats

Two exported composites in root eliminate per-renderer boilerplate:

- **`GraphBuilder`** ([`graph.go`](../graph.go)) — shared node/edge state with `AddNode`, `AddEdge`, `SetNodes`, `SetEdges`, `DedupEdges`, and `Build() Graph` (an immutable snapshot with `Nodes()` / `Edges()` accessors). Embedded by DOT, Mermaid, PlantUML, and the serialization graph renderers (JSON/YAML/TOML graph views). Tree-to-graph conversion flows through the `NodeEdgeAppender` interface (`AddTreeNodes`). _(Renamed from `GraphRendererMixin` on 2026-06-08.)_
- **`TableStore`** ([`tabledata.go`](../tabledata.go)) — shared table storage with `SetHeaders`, `AddRow`, `SetData`, `Data`, `SetFooter`, `HasFooter`. Embedded by delimited (CSV/TSV), serialization (JSON/YAML/TOML/JSONL), and markup (HTML/AsciiDoc/Streaming) renderers. _(Renamed/exported from `tableDataBase` on 2026-06-08.)_

## Format-Specific Notes

### JSON, YAML, TOML and JSONL

All four declare support for all three shapes (Table, Tree, Graph) and live in the `serialization` module. The primary API is streaming and row-by-row: `WriteJSON` / `RenderJSON`, `WriteYAML` / `RenderYAML`, `WriteTOML` / `RenderTOML` and `WriteJSONL` / `RenderJSONL` take a `*output.Table`; `MarshalTOMLFromTable` and `MarshalJSONLFromTable` are the `[]byte` convenience forms; `NewJSONTableRenderer` and friends are the legacy renderer structs behind them. Arbitrary values go through `output.RenderUnknown`.

### D2

D2 supports all three shapes: table data via `d2.NewD2FromTable`, and tree data via `d2.NewD2FromTree` or `GraphNode`/`GraphEdge` through `d2.RenderGraph`. D2 has richer domain-specific types than generic graph (shapes, arrows, SQL tables, classes) and lives in the `d2/` module with its own `Diagram` / `Node` / `Edge` types. It re-exports `D2NodeID`/`D2NodeLabel` from root.

### HTML

HTML supports table data (`markup.HTMLRenderer`) and tree data (`markup.HTMLTreeRenderer`). `markup.StreamingHTMLRenderer` provides true streaming for large datasets. Uses `html/template` for auto-escaping and `<tfoot>`/`footer-cell` CSS for the footer row.

### XMLWriter

`markup.XMLWriter` requires an `io.Writer` in its constructor. For string output, use with a `strings.Builder`:

```go
var buf strings.Builder
w := markup.NewXMLWriter(&buf)
_ = w.WriteHeader([]string{"Name", "Value"})
_ = w.WriteRow([]string{"Alice", "30"})
_ = w.WriteFooter([]string{"Total", "30"})
fmt.Print(buf.String())
```

### Diagram renderers (DOT, Mermaid, PlantUML)

All three embed root's `GraphBuilder`, honor `NodeStyle` and `EdgeStyle` for per-node and per-edge styling, and support Tree→graph conversion via `AddTreeNodes`. `DOTRenderer` exposes typed `RankDir`/`SplineStyle` enums plus `SetNodeSep`/`SetRankSep`/`SetGraphID`. `MermaidRenderer.SetCodeFence(bool)` toggles the markdown code fence (default on). IDs are escaped at render time through the `escape` module (`escape.SlugifyID`, `escape.MermaidText`, `escape.PlantUMLID`).

## Relationship to nom/ and tui/

`nom/` and `tui/` are **not output formats**. They are a separate, orthogonal subsystem for **real-time progress visualization** driven by an external workflow engine that emits events. They do not register in any of the three registries above, are not reachable via `RenderTable`/`RenderUnknown`, and do not appear in the shape matrix. The dependency points one way only: `nom/` requires root (`output` and `testhelpers`) and `tui/` requires `nom/` and `daghtml/`, while root imports neither.

### "Isn't nom/ just a fancy real-time tree?"

The **rendered output** is a tree, yes. But "just a fancy tree" undersells what makes it NOM-style rather than a live-re-rendering of `output.TreeRenderer`. nom/ and root's `tree` renderer share the _word_ "tree" but **share no types and no code path**:

| Concern             | Root `tree` format                  | `nom/`                                                                                                                                                                                                                                                         |
| ------------------- | ----------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Data source         | Static `*output.TreeNode` graph     | Live `nom.Event` stream (`EventSubscriber.OnEvent`)                                                                                                                                                                                                            |
| Node type           | `output.TreeNode`                   | `nom.ActivityNode` (separate type, no embedding, no conversion path)                                                                                                                                                                                           |
| Ordering            | Insertion order                     | **Self-resorting**: by `Status.Interest()` (failed > running > pending > completed); ties by elapsed-then-ID (`tree_priority.go`)                                                                                                                                        |
| Time-awareness      | None                                | Persistent cross-run CSV at `~/.cache/nom-timing.csv`; **median** of last ≤10 runs predicts pending durations                                                                                                                                                  |
| State model         | Single (`TreeNode`)                 | `ActivityNode` holds only an `ActivityID` (no shared pointer). All mutable fields consumed via immutable `ActivitySnapshot` copies taken under subscriber read lock (`SnapshotActivities()`). Eliminates the data race of the former shared-`*Activity` model. |
| Lifecycle           | One-shot `Render() (string, error)` | `InlineRenderer` with Start/Stop/Refresh, ANSI cursor-up redraw, 1s max-frame timer                                                                                                                                                                            |
| Package dep on root | —                                   | **Yes** — nom/ imports `output` for `GraphNode`/`GraphEdge`/`NodeStyle` types (ADR 007), enabling live diagram export via `Store()`. Adds only stdlib-like deps (branded-id).                                                                                     |

Strip the timing cache and the priority resorting and yes, you'd be left with a fancy real-time tree. Those two features — **time prediction** and **adaptive ordering** — are what make it NOM.

### nom/ architecture

Event-driven; no Bubble Tea dependency. Three layers:

- **Ingestion** — `nom.Event` is a sealed sum type with unexported `isEvent()` marker. Handlers route via exhaustive Go type switch on concrete event structs (`WorkflowStarted`, `ActivityStarted`, `ActivityCompleted`, `ActivityFailed`, etc.). No string dispatch, no accessor interfaces. Adding a new event type produces compile errors on every non-exhaustive switch.
- **State** — `NOMSubscriber` owns the activity map (`map[ActivityID]*Activity`), the `DependencyTree`, and the `TimingCache` under one `sync.RWMutex`. `Activity` holds temporal domain fields (Status, StartTime, EndTime, Err, etc.). Elapsed time is derived at snapshot time via `activity.elapsedAt(now)` — no per-tick mutation. `ActivityNode` in the tree holds only an `ActivityID` (no shared pointer); all mutable fields are consumed via immutable `ActivitySnapshot` copies taken under the subscriber read lock (`SnapshotActivities()`). Activity counts are incrementally cached (O(1)) via `applyCountsDelta` on every state transition.
- **Rendering** — `DependencyTree` renders the priority-sorted hierarchy; `InlineRenderer` does the in-place ANSI redraw **without** alt-screen takeover (`Refresh()` for on-demand updates, terminal-width-aware truncation, cursor hide/show lifecycle).

### tui/ — Bubble Tea interactive TUI (depends on nom/)

Wraps `nom/` with a full-screen Bubble Tea program.

- `tui.BubbleTeaProgressReporter` — the primary entry point. Implements a `ProgressReporter` contract (idle → running → completed/errored state machine via `WorkflowState`). Owns a `ProgressModel` and lazily starts the TUI on first report (double-checked locking).
- `tui.ProgressModel` — the Bubble Tea model; holds its own `workflowState` on the TUI goroutine. All model mutations flow through a `send()` dispatcher to eliminate cross-goroutine races.
- `tui.DisplayMode` — `DisplayModeNOM` (renders the dependency tree) vs `DisplayModeUniversal` (step-based progress, `nh darwin switch` style).
- `Subscriber()` exposes the underlying `*nom.NOMSubscriber` so callers can feed events.

### Where to look next

- Module map and per-module `go.mod` details: [`AGENTS.md`](../AGENTS.md#module-map).
- Domain vocabulary (Activity, Workflow, DependencyTree, etc.): [`docs/DOMAIN_LANGUAGE.md`](DOMAIN_LANGUAGE.md).
- Design rationale for the shape matrix and the registry pattern: [`docs/adr/002-shape-capability-matrix.md`](adr/002-shape-capability-matrix.md).
- Footer row behavior: [`docs/adr/004-footer-row.md`](adr/004-footer-row.md).
