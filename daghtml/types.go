package daghtml

// Node represents a single node in the DAG visualization.
type Node struct {
	// ID is the unique identifier for this node. Edge From/To values reference this.
	ID string `json:"id"`

	// Label is the display text shown inside the node rectangle.
	// May include emoji or icon characters prefixed to the name.
	Label string `json:"label"`

	// Color is the CSS color or var() reference used for the node's border
	// and left accent bar. Example: "var(--success)" or "#e8a838".
	Color string `json:"color"`

	// Tooltip is optional multi-line text shown in the SVG <title> element
	// (appears as a native browser tooltip on hover). Use " | " as a field
	// separator to match the existing visual convention.
	Tooltip string `json:"tooltip,omitempty"`

	// Error, when true, renders a small red dot in the top-right corner of
	// the node to flag failed or problematic nodes.
	Error bool `json:"error,omitzero"`
}

// Edge represents a directed edge in the DAG. The visual direction is From → To,
// meaning From is the upstream (dependency) and To is the downstream (dependent).
type Edge struct {
	// From is the ID of the source (upstream) node.
	From string `json:"from"`

	// To is the ID of the target (downstream) node.
	To string `json:"to"`

	// Label is optional text describing the relationship (for example
	// "founder" or "works for"). It renders as the edge's SVG <title>
	// tooltip, so hovering the edge reveals it without cluttering the
	// layout. Unlabelled edges omit the field.
	Label string `json:"label,omitempty"`
}

// DAG is the complete graph data model consumed by the HTML renderer.
// Duplicate node IDs are NOT deduplicated: every node renders, and edges
// referencing a duplicated ID bind to its last occurrence (the JS idMap
// overwrites earlier entries). Edges referencing unknown node IDs are
// silently dropped at render time. Duplicate edges (same From/To pair)
// are deduplicated at render time as well.
type DAG struct {
	// Nodes is the list of all nodes in the graph.
	Nodes []Node `json:"nodes"`

	// Edges is the list of directed edges connecting nodes.
	Edges []Edge `json:"edges"`
}

// Issue describes one structural problem found by [DAG.Validate]. The
// renderer silently tolerates every issue class, so Validate exists for
// hosts that want to surface them instead.
type Issue struct {
	// Kind names the problem class: "duplicate-node", "unknown-endpoint",
	// "self-loop", or "duplicate-edge".
	Kind string

	// Subject is the node ID, or the "from->to" pair, the issue was found on.
	Subject string

	// Message is the human-readable description.
	Message string
}

// String renders the issue as "kind: subject — message".
func (i Issue) String() string { return i.Kind + ": " + i.Subject + " — " + i.Message }

// Validate returns the structural problems of the DAG that the renderer
// would silently tolerate: duplicate node IDs, edges referencing unknown
// node IDs, self-loops, and duplicate edges. An empty result means the DAG
// is structurally clean. Validate never mutates the DAG and never errors —
// every finding is data, not a failure to render.
func (d DAG) Validate() []Issue {
	seen := make(map[string]int, len(d.Nodes))

	var issues []Issue

	for _, n := range d.Nodes {
		seen[n.ID]++
		if seen[n.ID] == 2 {
			issues = append(issues, Issue{
				Kind:    "duplicate-node",
				Subject: n.ID,
				Message: "node ID appears more than once; edges bind to the last occurrence",
			})
		}
	}

	edgeSeen := make(map[string]int, len(d.Edges))
	for _, e := range d.Edges {
		key := e.From + "->" + e.To
		edgeSeen[key]++

		if _, ok := seen[e.From]; !ok {
			issues = append(issues, Issue{
				Kind:    "unknown-endpoint",
				Subject: key,
				Message: "edge source \"" + e.From + "\" has no node and will be dropped at render time",
			})
		}

		if _, ok := seen[e.To]; !ok {
			issues = append(issues, Issue{
				Kind:    "unknown-endpoint",
				Subject: key,
				Message: "edge target \"" + e.To + "\" has no node and will be dropped at render time",
			})
		}

		if e.From == e.To && seen[e.From] > 0 {
			issues = append(issues, Issue{
				Kind:    "self-loop",
				Subject: key,
				Message: "edge connects a node to itself",
			})
		}

		if edgeSeen[key] == 2 {
			issues = append(issues, Issue{
				Kind:    "duplicate-edge",
				Subject: key,
				Message: "edge appears more than once; the JS renderer keeps one",
			})
		}
	}

	return issues
}

// NodeCount returns the number of nodes in the DAG.
func (d DAG) NodeCount() int { return len(d.Nodes) }

// EdgeCount returns the number of edges in the DAG.
func (d DAG) EdgeCount() int { return len(d.Edges) }

// IsEmpty returns true if the DAG has no nodes.
func (d DAG) IsEmpty() bool { return len(d.Nodes) == 0 }
