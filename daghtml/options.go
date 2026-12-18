package daghtml

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Direction is the flow direction of the layered layout. Down (the
// default) places layer 0 at the top; Right places layer 0 at the left.
type Direction string

// The four supported layout directions.
const (
	DirectionDown  Direction = "down"
	DirectionRight Direction = "right"
	DirectionLeft  Direction = "left"
	DirectionUp    Direction = "up"
)

// AllDirections lists every accepted Direction value. Exported per the
// ADR 013 error contract (it populates Allowed-style listings).
//
//nolint:gochecknoglobals // canonical All* enumeration, project convention
var AllDirections = []Direction{DirectionDown, DirectionRight, DirectionLeft, DirectionUp}

// String returns the direction's literal form (used in error messages).
func (d Direction) String() string { return string(d) }

// jsDirection maps the direction to the keyword the embedded layout engine
// understands ("TB"/"LR"/"RL"/"BT").
func (d Direction) jsDirection() string {
	switch d {
	case DirectionDown:
		return "TB"
	case DirectionRight:
		return "LR"
	case DirectionLeft:
		return "RL"
	case DirectionUp:
		return "BT"
	default:
		return "TB"
	}
}

// InvalidOptionError reports an option combination the renderer refuses.
// Consumers extract it with errors.AsType[*InvalidOptionError] (Go 1.26+).
type InvalidOptionError struct {
	// Option is the option name as callers write it (e.g. "WithHeight").
	Option string

	// Value is the rejected value, rendered for humans.
	Value string

	// Reason explains why the value is invalid.
	Reason string
}

// Error implements the error interface.
func (e *InvalidOptionError) Error() string {
	return fmt.Sprintf("daghtml: invalid %s value %s: %s", e.Option, e.Value, e.Reason)
}

// Option configures the DAG HTML renderer via functional options.
type Option func(*config)

type config struct {
	title        string
	subtitle     string
	containerID  string
	dataID       string
	height       int
	footer       string
	direction    Direction
	showLabels   bool
	legend       []LegendEntry
	nonce        string
	nonceSet     bool
	scriptSrc    string
	scriptSrcSet bool
	emptyHint    string
	searchable   bool
	findings     bool
}

func defaultConfig() config {
	return config{
		title:        "DAG Visualization",
		subtitle:     "",
		containerID:  "dag-container",
		dataID:       "dag-data",
		height:       500,
		footer:       "",
		direction:    DirectionDown,
		showLabels:   false,
		legend:       nil,
		nonce:        "",
		nonceSet:     false,
		scriptSrc:    "",
		scriptSrcSet: false,
		emptyHint:    "",
		searchable:   false,
		findings:     false,
	}
}

// validate reports the config combinations the renderer refuses. The
// renderer never silently "fixes" a nonsensical option — it returns a
// typed error instead.
func (c config) validate() error {
	if c.height <= 0 {
		return &InvalidOptionError{
			Option: "WithHeight",
			Value:  strconv.Itoa(c.height),
			Reason: "height must be positive",
		}
	}

	if c.containerID == "" {
		return &InvalidOptionError{
			Option: "WithContainerID",
			Value:  `""`,
			Reason: "container ID must not be empty",
		}
	}

	if c.dataID == "" {
		return &InvalidOptionError{
			Option: "WithDataID",
			Value:  `""`,
			Reason: "data ID must not be empty",
		}
	}

	if c.containerID == c.dataID {
		return &InvalidOptionError{
			Option: "WithContainerID/WithDataID",
			Value:  c.containerID,
			Reason: "container and data IDs must differ (the data script lives inside the container)",
		}
	}

	if c.nonceSet && !validCSPNonce(c.nonce) {
		return &InvalidOptionError{
			Option: "WithNonce",
			Value:  strconv.Quote(c.nonce),
			Reason: "must match the CSP nonce grammar: letters, digits, '+', '/', '-', '_', then at most two '='",
		}
	}

	if c.scriptSrcSet && strings.TrimSpace(c.scriptSrc) == "" {
		return &InvalidOptionError{
			Option: "WithScriptSrc",
			Value:  strconv.Quote(c.scriptSrc),
			Reason: "script URL must not be empty",
		}
	}

	if slices.Contains(AllDirections, c.direction) {
		return nil
	}

	return &InvalidOptionError{
		Option: "WithDirection",
		Value:  string(c.direction),
		Reason: "must be one of down, right, left, up",
	}
}

// WithTitle sets the page <title> and visible header text.
func WithTitle(title string) Option {
	return func(c *config) { c.title = title }
}

// WithSubtitle sets the subtitle text shown below the title.
func WithSubtitle(subtitle string) Option {
	return func(c *config) { c.subtitle = subtitle }
}

// WithContainerID overrides the HTML element ID for the graph container div.
// Use this when embedding multiple graphs on a single page.
func WithContainerID(id string) Option {
	return func(c *config) { c.containerID = id }
}

// WithDataID overrides the HTML element ID for the <script> tag holding the
// DAG JSON data. Must be unique per page when embedding multiple graphs.
func WithDataID(id string) Option {
	return func(c *config) { c.dataID = id }
}

// WithHeight sets the graph container height in pixels (default 500).
func WithHeight(height int) Option {
	return func(c *config) { c.height = height }
}

// WithFooter sets the footer text shown at the bottom of a full page.
func WithFooter(footer string) Option {
	return func(c *config) { c.footer = footer }
}

// WithDirection sets the flow direction of the layered layout
// (default [DirectionDown]).
func WithDirection(d Direction) Option {
	return func(c *config) { c.direction = d }
}

// WithEdgeLabels renders each labelled edge's label as visible text at the
// edge midpoint instead of keeping it hover-only in the SVG <title>.
func WithEdgeLabels(show bool) Option {
	return func(c *config) { c.showLabels = show }
}

// LegendEntry is one row of the optional legend block rendered beneath
// the graph: a color swatch and its meaning.
type LegendEntry struct {
	// Color is the CSS color or var() reference of the swatch.
	Color string `json:"color"`

	// Label is the meaning of the swatch.
	Label string `json:"label"`
}

// WithLegend renders a legend block beneath the graph, one swatch and
// label per entry. An empty slice renders no legend.
func WithLegend(entries []LegendEntry) Option {
	return func(c *config) { c.legend = entries }
}

// WithNonce switches the rendered page to a nonce-based CSP: the inline
// <style> and <script> elements carry nonce="<n>" attributes and the
// Content-Security-Policy meta allows 'nonce-<n>' instead of
// 'unsafe-inline'. Pair it with the host's own CSP header using the same
// nonce. No effect on [GraphHTML] sections (they render no CSP meta), but
// their executable scripts carry the nonce attribute there too.
//
// The nonce must satisfy the CSP nonce grammar (the base64-value production
// of CSP Level 3: letters, digits, '+', '/', '-', '_', then at most two
// trailing '='). Anything else, an empty string included, is rejected
// with an [*InvalidOptionError]: a browser drops a malformed nonce-source
// expression and silently refuses to run the page's scripts.
func WithNonce(nonce string) Option {
	return func(c *config) {
		c.nonce = nonce
		c.nonceSet = true
	}
}

// validCSPNonce reports whether nonce is a CSP nonce-source value, i.e. the
// base64-value production of CSP Level 3 (section 6.1.4.2): one or more
// ALPHA / DIGIT / "+" / "/" / "-" / "_" characters, then at most two "=".
func validCSPNonce(nonce string) bool {
	body := strings.TrimRight(nonce, "=")
	if body == "" || len(nonce)-len(body) > maxCSPNoncePadding {
		return false
	}

	for _, char := range body {
		switch {
		case char >= 'a' && char <= 'z', char >= 'A' && char <= 'Z', char >= '0' && char <= '9':
		case char == '+', char == '/', char == '-', char == '_':
		default:
			return false
		}
	}

	return true
}

// maxCSPNoncePadding is the number of trailing '=' a CSP base64-value may carry.
const maxCSPNoncePadding = 2

// WithScriptSrc loads the library script from src (a same-origin path or a
// full URL) instead of inlining it: the graph section emits a reference to
// the file and keeps owning the JSON data block and the init call. Serve
// [Script] from that URL. Combine with [WithNonce] on nonce-policy pages;
// the reference carries the nonce attribute as well.
func WithScriptSrc(src string) Option {
	return func(c *config) {
		c.scriptSrc = src
		c.scriptSrcSet = true
	}
}

// WithEmptyHint sets a custom hint shown when the DAG has no nodes
// (default: a generic "no data" panel).
func WithEmptyHint(hint string) Option {
	return func(c *config) { c.emptyHint = hint }
}

// WithSearchable adds a filter box above the graph. Typing dims every node
// whose ID or label does not match the query (case-insensitive); clearing
// the query restores the full graph.
func WithSearchable(enable bool) Option {
	return func(c *config) { c.searchable = enable }
}

// WithFindingsNotice runs [DAG.Validate] at render time and surfaces any
// structural findings in a dismissible notice above the graph, so silent
// renderer tolerances (dropped edges, duplicate IDs) become visible.
func WithFindingsNotice(enable bool) Option {
	return func(c *config) { c.findings = enable }
}
