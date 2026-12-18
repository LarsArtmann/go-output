// Package daghtml renders directed acyclic graphs (DAGs) as self-contained,
// interactive HTML pages with an embedded Sugiyama layered layout algorithm.
//
// The visualization includes:
//   - SVG-based graph with cubic bezier edges
//   - Sugiyama layout (Kahn's rank assignment + adaptive-pass barycenter
//     crossing reduction; 2 sweeps above 300 nodes / 800 edges, 4 below)
//   - Four flow directions via [WithDirection] (down/right/left/up)
//   - Pan, zoom (wheel + pinch around the gesture midpoint), arrow-key node
//     navigation, keyboard +/- zoom, and click-to-highlight connected subgraph
//   - Touch support (1-finger pan, 2-finger pinch-zoom, pan re-arms when one
//     finger lifts)
//   - Layer depth labels, an optional legend ([WithLegend]), visible edge
//     labels ([WithEdgeLabels]), and a filter box ([WithSearchable])
//   - Node tooltips with arbitrary metadata; labels wider than their box are
//     clipped to an ellipsis with the full text kept in the tooltip
//   - View-box deep-linking (restored from the URL hash on reload)
//   - Dark theme with CSS custom properties (overridable), a
//     prefers-color-scheme light palette, and a print stylesheet
//   - Structural validation ([DAG.Validate]) with an optional in-page
//     findings notice ([WithFindingsNotice]) and a nonce-based CSP variant
//     ([WithNonce])
//
// # Quick start
//
//	dag := daghtml.DAG{
//	    Nodes: []daghtml.Node{
//	        {ID: "a", Label: "Fetch", Color: "var(--success)"},
//	        {ID: "b", Label: "Parse", Color: "var(--accent)"},
//	        {ID: "c", Label: "Save", Color: "var(--error)", Error: true},
//	    },
//	    Edges: []daghtml.Edge{
//	        {From: "a", To: "b"},
//	        {From: "b", To: "c"},
//	    },
//	}
//	html, err := daghtml.Render(dag, daghtml.WithTitle("My Pipeline"))
//
// # Embedding in a host page
//
// For embedding just the graph section in an existing dashboard, use
// [GraphHTML] instead of [Render]. The host page must define the CSS
// custom properties (--bg, --surface, --accent, etc.) or include the
// graph CSS via [StyleSheet].
package daghtml
