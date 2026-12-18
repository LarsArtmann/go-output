package daghtml

import (
	"bytes"
	"fmt"
	"html/template"
	"io"
	"strings"
)

// pageData is the data model for the HTML templates.
type pageData struct {
	Title       string
	Subtitle    string
	CSS         template.CSS
	JS          template.JS
	JSON        template.JS
	ContainerID string
	DataID      string
	Height      int
	Footer      string
	Nonce       string
	ScriptSrc   string
	Direction   string
	ShowLabels  bool
	EmptyHint   string
	Searchable  bool
	Legend      []LegendEntry
	Findings    []string
}

const pageTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
{{if .Nonce}}<meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'nonce-{{.Nonce}}'; script-src 'nonce-{{.Nonce}}'; base-uri 'none'; frame-ancestors 'none';">
{{else if .ScriptSrc}}<meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline' 'self'; base-uri 'none'; frame-ancestors 'none';">
{{else}}<meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; base-uri 'none'; frame-ancestors 'none';">
{{end}}<title>{{.Title}}</title>
<style{{if .Nonce}} nonce="{{.Nonce}}"{{end}}>
{{.CSS}}
</style>
</head>
<body>
<header>
<h1><span class="logo-dot"></span>{{.Title}}</h1>
{{if .Subtitle}}<p class="subtitle">{{.Subtitle}}</p>{{end}}
</header>
{{template "graphSection" .}}
{{if .Footer}}<div class="footer"><span>{{.Footer}}</span></div>{{end}}
</body>
</html>`

const graphSectionTemplate = `{{define "graphSection"}}<div id="{{.ContainerID}}" class="dag-container" style="min-height:{{.Height}}px">
  {{if .Findings}}<div class="graph-findings" role="alert">
  <strong>{{len .Findings}} structural finding(s):</strong>
  <ul>{{range .Findings}}
    <li>{{.}}</li>{{end}}
  </ul>
</div>
{{end}}{{if .Searchable}}<div class="graph-search">
  <input type="search" class="graph-search-input" placeholder="Filter nodes by id or label&hellip;" aria-label="Filter nodes">
</div>
{{end}}  <div class="graph-controls">
    <button class="graph-zoom-in" title="Zoom in" aria-label="Zoom in">+</button>
    <button class="graph-zoom-out" title="Zoom out" aria-label="Zoom out">&#8722;</button>
    <button class="graph-fit" title="Fit to view" aria-label="Fit to view">&#8962;</button>
  </div>
  <div class="graph-info">Scroll/pinch to zoom &middot; Drag to pan &middot; Click node to highlight</div>
  <div class="graph-live" aria-live="polite" role="status"></div>
</div>
<script type="application/json" id="{{.DataID}}">{{.JSON}}</script>
{{if .ScriptSrc}}<script src="{{.ScriptSrc}}"{{if .Nonce}} nonce="{{.Nonce}}"{{end}}></script>
{{else}}<script{{if .Nonce}} nonce="{{.Nonce}}"{{end}}>{{.JS}}</script>{{end}}
<script{{if .Nonce}} nonce="{{.Nonce}}"{{end}}>initDAGGraph("{{.ContainerID}}", "{{.DataID}}", { direction: "{{.Direction}}", showEdgeLabels: {{.ShowLabels}}, emptyHint: "{{.EmptyHint}}" });</script>
{{if .Legend}}<div class="graph-legend">
  <ul>{{range .Legend}}
    <li><span class="graph-legend-swatch" style="background:{{.Color}}"></span>{{.Label}}</li>{{end}}
  </ul>
</div>{{end}}{{end}}`

// The page and the graph section share one template namespace: the page
// invokes the {{define "graphSection"}} body that the section templates
// carry, so both stay in sync by construction.
//
//nolint:gochecknoglobals // Package-level compiled template (parsed once at init).
var compiledPage = template.Must(template.New("page").Parse(pageTemplate + graphSectionTemplate))

// prepareRender applies options to the default config, validates the
// result, runs the findings pass, and serializes the DAG to JSON. Used by
// [Render], [Write], and [GraphHTML] to share their preamble.
func prepareRender(opts []Option, dag DAG) (pageData, error) {
	cfg := defaultConfig()
	for _, opt := range opts {
		opt(&cfg)
	}

	if err := cfg.validate(); err != nil {
		return pageData{}, err
	}

	jsonData, err := dagToJSON(dag)
	if err != nil {
		return pageData{}, fmt.Errorf("serialize DAG: %w", err)
	}

	if !dag.IsEmpty() {
		cfg.emptyHint = ""
	}

	var findings []string
	if cfg.findings {
		for _, issue := range dag.Validate() {
			findings = append(findings, issue.String())
		}
	}

	return pageData{
		Title:       cfg.title,
		Subtitle:    cfg.subtitle,
		ContainerID: cfg.containerID,
		DataID:      cfg.dataID,
		Height:      cfg.height,
		Footer:      cfg.footer,
		Nonce:       cfg.nonce,
		ScriptSrc:   cfg.scriptSrc,
		Direction:   cfg.direction.jsDirection(),
		ShowLabels:  cfg.showLabels,
		EmptyHint:   cfg.emptyHint,
		Searchable:  cfg.searchable,
		Legend:      cfg.legend,
		Findings:    findings,
		JSON:        template.JS(jsonData), //nolint:gosec // G203: HTML-escaped JSON via SetEscapeHTML(true)
	}, nil
}

// Render produces a complete, self-contained HTML page with an interactive
// Sugiyama-layered DAG visualization. The output includes all CSS and
// JavaScript inline (no external dependencies, no network requests) unless
// [WithScriptSrc] points the page at an external copy of the library script.
//
// The page carries its own Content-Security-Policy meta element. Pages meant
// for a nonce-based policy must pass [WithNonce]; see the package
// documentation.
func Render(dag DAG, opts ...Option) (string, error) {
	data, err := prepareRender(opts, dag)
	if err != nil {
		return "", err
	}

	data.CSS = template.CSS(graphCSS) //nolint:gosec // G203: trusted embedded CSS, not user input
	data.JS = template.JS(graphJS)    //nolint:gosec // G203: trusted embedded JS, not user input

	var buf bytes.Buffer
	if err := compiledPage.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("render HTML: %w", err)
	}

	return buf.String(), nil
}

// Write writes a complete, self-contained HTML page directly to w. The
// template executes into the writer — no intermediate page-sized string —
// so large graphs stream without doubling peak memory.
func Write(w io.Writer, dag DAG, opts ...Option) error {
	data, err := prepareRender(opts, dag)
	if err != nil {
		return err
	}

	data.CSS = template.CSS(graphCSS) //nolint:gosec // G203: trusted embedded CSS, not user input
	data.JS = template.JS(graphJS)    //nolint:gosec // G203: trusted embedded JS, not user input

	if err := compiledPage.Execute(w, data); err != nil {
		return fmt.Errorf("write HTML: %w", err)
	}

	return nil
}

// GraphHTML returns just the graph container, controls, JSON data, and
// JavaScript (inlined, or referenced when [WithScriptSrc] is set), without
// the surrounding <html>, <head>, and <body> tags.
//
// Use this to embed the DAG visualization inside an existing HTML page or
// dashboard tab. The host page must define the CSS custom properties
// (--bg, --surface, --accent, --success, --error, etc.) or include the
// graph CSS via [StyleSheet], and its Content Security Policy governs the
// section: pass [WithNonce] when the page requires nonces for inline scripts.
func GraphHTML(dag DAG, opts ...Option) (string, error) {
	data, err := prepareRender(opts, dag)
	if err != nil {
		return "", err
	}

	data.JS = template.JS(graphJS) //nolint:gosec // G203: trusted embedded JS, not user input

	var buf bytes.Buffer
	if err := compiledPage.ExecuteTemplate(&buf, "graphSection", data); err != nil {
		return "", fmt.Errorf("render graph section: %w", err)
	}

	return buf.String(), nil
}

// StyleSheet returns the CSS used by the DAG visualization as a string.
// Use this when embedding the graph in a host page via [GraphHTML].
func StyleSheet() string {
	return graphCSS
}

// Script returns the JavaScript used by the DAG visualization as a string.
// Use this when embedding the graph in a host page via [GraphHTML].
func Script() string {
	return graphJS
}

// FindingsText formats []Issue as one "kind: subject — message" line per
// finding. Hosts that run [DAG.Validate] themselves can use it instead of
// re-implementing the formatting.
func FindingsText(issues []Issue) string {
	lines := make([]string, 0, len(issues))
	for _, issue := range issues {
		lines = append(lines, issue.String())
	}

	return strings.Join(lines, "\n")
}
