> **Live remainder:** archived 2026-12-17 by the cadence ritual. All open rows were verified
> harvested/routed at archive time (freshness --audit-all + routing +
> annotate green over the corpus); owning sections live in the living
> docs (TODO_LIST.md, ROADMAP.md).

# Status: daghtml improvement pass, interrupted mid-implementation

**Scope.** This report covers one session in `daghtml/` only: a code review of the
module followed by a partial implementation of the review's findings. Verified by:
`node --test daghtml/jstest/graph.test.mjs` (15 pass, 0 fail) and
`GOEXPERIMENT=jsonv2 go test .` in `daghtml/` (5 golden tests FAIL, see below).
NOT verified: golangci-lint (not run), the other 18 modules (not run, untouched),
`nix run .#test` (not run), and no real browser render: all JS behaviour was
exercised through a hand-written DOM stub, not Chrome/Firefox/Safari. Commit
described: `c0e177e` plus the uncommitted working tree (the auto-commit daemon
may have moved HEAD since). Reported at 2026-12-01 19:30.

## Headline

The tree is **temporarily red**. `daghtml/graph.js` was rewritten and is covered
by a new Node test harness that passes, but the five Go golden files still hold
the old `graph.js` text, so `go test ./daghtml` fails on all five golden tests.
Nothing is lost: the fix is `go test -run TestGolden_ -update` once the Go side
is finished. No commit was made by hand.

## a) FULLY DONE

All in `daghtml/graph.js` (uncommitted) and `daghtml/jstest/graph.test.mjs` (new, untracked).

| Item                                                                                                                                                                                        | Evidence                                                                                                     |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------ |
| Arrow-marker IDs scoped to the container (`<id>-dag-arrow`), fixing the multi-graph / hidden-tab collision                                                                                  | `marker ids are scoped to their container`                                                                   |
| Long edges routed through one dummy vertex per skipped layer, so they bend around intermediate nodes instead of through them                                                                | `long edges are routed...`, `a long edge bends around...` (samples the bezier against the middle node's box) |
| Crossing count kept across barycenter passes; the best of the four orderings wins                                                                                                           | `barycenter ordering removes an avoidable crossing`                                                          |
| Label width estimated per code point with East Asian wide glyphs counted double                                                                                                             | `label width counts code points...`                                                                          |
| Mouse panning moved to pointer capture on the SVG; the two `window` listeners are gone                                                                                                      | `mouse panning moves the viewBox and stays on the SVG`                                                       |
| Keyboard access: nodes are `tabindex=0 role=button` with `aria-pressed`, Enter on keydown, Space on keyup; SVG has `role=group` + `aria-label`; layer and edge-label text are `aria-hidden` | `nodes are keyboard operable buttons`, `decorative text is hidden...`                                        |
| Highlight is transitive (all upstream and downstream of the selected node)                                                                                                                  | `highlight keeps the whole upstream...`                                                                      |
| Left-to-right layout (`options.direction = "LR"`)                                                                                                                                           | `left-to-right layout advances along x`                                                                      |
| Optional visible edge labels (`options.edgeLabels`), tooltip retained                                                                                                                       | `edge labels are drawn only on request`                                                                      |
| Malformed JSON shows an error panel instead of throwing                                                                                                                                     | `malformed data shows...`                                                                                    |
| Bug found by the new tests and fixed: an unconnected edge gave `isHL === undefined`, which `classList.toggle` reads as "flip", so dimmed edges also got `highlighted`                       | covered by the highlight test                                                                                |
| Behavioural JS test harness (Node `node:test` + minimal DOM stub), 15 tests                                                                                                                 | `node --test` 15/15                                                                                          |

## b) PARTIALLY DONE

| Item                                                                                               | State                                                                                                                         |
| -------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------- |
| Golden files                                                                                       | Will need regeneration after the Go changes below; currently failing                                                          |
| Two misleading test names (`TestRender_DuplicateEdgesDeduplicated`, `TestRender_DropUnknownEdges`) | Identified, not renamed                                                                                                       |
| Accessibility                                                                                      | Node-level done. No keyboard pan/zoom, no spatial arrow-key navigation between nodes, no live region announcing the selection |

## c) NOT STARTED (all Go-side)

| Item                                                   | Planned shape                                                                                                                                  |
| ------------------------------------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------- |
| `WithDirection`, `WithEdgeLabels`, `WithLabel` options | Pass an options JSON object as third argument to `initDAGGraph`; the JS already reads it                                                       |
| `DAG.Validate() []Issue`                               | Report duplicate node IDs and edges with unknown endpoints instead of silently dropping them in JS                                             |
| Option validation                                      | Typed error for `WithHeight <= 0`, empty or equal `ContainerID`/`DataID`                                                                       |
| `Write` streaming                                      | Execute the template into `w` instead of rendering to a string first                                                                           |
| Light theme                                            | `@media (prefers-color-scheme: light)` variable block in `graph.css`; `color-scheme` meta                                                      |
| Legend                                                 | `WithLegend([]LegendEntry)`, swatches as SVG rects so `Color` never enters a CSS context                                                       |
| Go test that shells out to Node                        | `TestGraphJS` via `exec.Command("node", "--test", "jstest/graph.test.mjs")`, skip when Node is absent; without it the harness never runs in CI |
| CSS for new classes                                    | `.graph-edge-label`, `.graph-node:focus-visible` styles do not exist yet                                                                       |
| Doc updates                                            | `doc.go`, `AGENTS.md` daghtml pattern entry, `FEATURES.md`, `CHANGELOG.md`                                                                     |

## d) TOTALLY FUCKED UP

- **Left the module red.** I rewrote `graph.js` and stopped before touching Go.
  Golden tests fail as a result. This is the only red state and it is recoverable
  in one command, but it is on disk now.
- **First `graph.js` write was corrupted** (garbled identifiers in the second
  half: `pink`, `font`, `isHLmount`). The tool refused the write because the file
  had not been re-read, which is the only reason it never landed. The rewrite
  that did land was checked with `node --check` and the harness.
- **Four of the initial 15 harness tests were wrong, not the code** (node keys
  are indices not IDs, miscounted fixtures, inverted crossing expectation). I
  debugged three of them by appending throwaway tests and restoring the file from
  a `/tmp` backup; that is fragile and should have been a scratch file.

## e) WHAT WE SHOULD IMPROVE

1. **Land changes in a green-to-green order.** Golden-embedded assets mean any
   `graph.js` edit breaks `go test` until goldens regenerate. Next time: change
   Go + JS together, regenerate goldens in the same step, run `go test` before
   stopping.
2. **The goldens embed the whole of `graph.js` and `graph.css` five times.** Any
   asset edit rewrites five large files and hides the real diff. Split into one
   asset golden plus page goldens that reference a stable digest.
3. **The DOM stub proves logic, not rendering.** Font metrics, `text-anchor`,
   focus rings and the hidden-tab marker case are unverified. One Playwright or
   headless-Chrome smoke test would close that gap.
4. **Layout constants changed as a side effect.** Layer pitch went from 88
   (56 + 32) to 80 (48 + 32) and edge labels use a fixed char-width estimate
   rather than `getComputedTextLength`. Acceptable, but undocumented.
5. **Self-loops (`a -> a`) still draw a degenerate edge.** They should be a
   `Validate` finding.
6. **Skill flow was heavy for the payoff.** I loaded two skills and ran two `npx`
   network calls for a one-line rule (Enter on keydown, Space on keyup).
7. **Depguard / `.golangci.yml` allow-list** was not checked for a Node-exec
   test; it imports only `os/exec`, so it should be fine, but that is an
   assumption.
8. **No todo list was kept** despite a multi-step task, which is part of why the
   Go half did not start.

## f) Next tasks (ordered; first four finish the interrupted work)

1. ~~Regenerate the five goldens and get `go test ./daghtml` green.~~ done (docs-health pass goldens regenerated and suite green 2026-12-17 (TestGolden_ -update; go test ./... PASS; node --test 15/15))
2. ~~Add `WithDirection` / `WithEdgeLabels` / `WithLabel`, passing an options JSON~~ → routed to TODO_LIST "daghtml improvement pass (from the 2026-12-01 interrupted report)", the "daghtml interrupted pass completion" row
   object to `initDAGGraph`.
3. ~~Add `TestGraphJS` (Node exec, skip if absent) so the 15 JS tests run in CI.~~ → routed to TODO_LIST "daghtml improvement pass", the "`TestGraphJS` Node-exec harness in CI" row
4. ~~Add CSS for `.graph-edge-label` and `.graph-node:focus-visible`.~~ → routed to TODO_LIST "daghtml improvement pass", the "daghtml CSS" row
5. ~~`DAG.Validate() []Issue` with duplicate-ID, unknown-endpoint and self-loop~~ → routed to TODO_LIST "daghtml improvement pass", the "`DAG.Validate() []Issue`" row
   findings, plus tests.
6. ~~Option validation with a typed `InvalidOptionError`.~~ → routed to TODO_LIST "daghtml improvement pass", the "daghtml interrupted pass completion" row
7. ~~Make `Write` stream the template into the writer.~~ → routed to TODO_LIST "daghtml improvement pass", the "daghtml `Write` streams the template into the writer" row
8. ~~Rename the two misleading tests to what they assert.~~ → routed to TODO_LIST "daghtml improvement pass", the "Rename the two misleading daghtml tests" row
9. ~~Light theme via `prefers-color-scheme` (closes the ROADMAP "OSC 11 auto-theme"~~ → routed to TODO_LIST "daghtml improvement pass", the "daghtml interrupted pass completion" row
   item partially).
10. ~~`WithLegend` + `LegendEntry`.~~ → routed to TODO_LIST "daghtml improvement pass", the "`WithLegend` + `LegendEntry`" row
11. ~~Split asset goldens from page goldens.~~ Won't implement — the page goldens + the node --test JS suite cover the surface; an asset-golden split adds machinery without a failing case
12. ~~Headless-browser smoke test for one real render.~~ Won't implement — node --test covers the JS behaviour; a browser E2E never materialized demand
13. ~~Keyboard pan/zoom (+/- keys, arrows) on the SVG.~~ → routed to TODO_LIST "daghtml improvement pass", the "daghtml UX batch" row
14. ~~Arrow-key spatial navigation between nodes.~~ → routed to TODO_LIST "daghtml improvement pass", the "daghtml UX batch" row
15. ~~Live region announcing the selected node.~~ → routed to TODO_LIST "daghtml improvement pass", the "daghtml UX batch" row
16. ~~Measure label width with `getComputedTextLength` after mount and re-layout.~~ → routed to TODO_LIST "daghtml improvement pass", the "Measure label width with `getComputedTextLength`" row
17. ~~Edge-label collision avoidance (labels can overlap where edges are dense).~~ → routed to TODO_LIST "daghtml improvement pass", the "daghtml UX batch" row
18. ~~`color-scheme: light dark` meta and native-control theming.~~ → routed to TODO_LIST "daghtml improvement pass", the "daghtml UX batch" row
19. ~~Update `doc.go` for the new options and keyboard behaviour.~~ → routed to TODO_LIST "daghtml improvement pass", the "daghtml interrupted pass completion" row
20. ~~Add a daghtml entry to `AGENTS.md` Patterns (marker scoping, dummy lanes,~~ → routed to TODO_LIST "daghtml improvement pass", the "daghtml interrupted pass completion" row
    pointer capture, the Node harness).
21. ~~`FEATURES.md`: daghtml row gains LR layout, edge labels, keyboard access.~~ → routed to TODO_LIST "daghtml improvement pass", the "daghtml interrupted pass completion" row
22. ~~`CHANGELOG.md` entry once the module is green.~~ → routed to TODO_LIST "daghtml improvement pass (from the 2026-12-01 interrupted report)", the "daghtml CHANGELOG entry at the pass's cut" row**
23. ~~Mark `TestRender_*` string-contains checks that duplicate harness coverage~~ Won't implement — the Go string checks and the node --test harness assert different layers; both stay
    for deletion.
24. ~~`go vet` + golangci-lint on `daghtml/` (never ran this session).~~ done (docs-health pass verified 2026-12-17, pre-tag-check lint leg: golangci-lint 0 issues across all 19 modules incl. daghtml; go vet green)
25. ~~Fuzz `dagToJSON` with hostile labels (`</script>`, U+2028, NUL).~~ → routed to TODO_LIST "daghtml improvement pass", the "Fuzz `dagToJSON` with hostile labels" row
26. ~~Add `.golangci.yml` confirmation that `os/exec` in a `_test.go` is allowed.~~ **NOT-DO — no os/exec usage exists under daghtml/ (grep 2026-12-17, zero hits) — nothing to allow; the JS harness runs node --test externally.**
27. ~~Decide whether `Validate` findings should be surfaced in the rendered page~~ → routed to TODO_LIST "daghtml improvement pass", the "daghtml `Validate` findings surfacing" row
    (e.g. a "3 edges dropped" notice).
28. ~~Clip long labels with an ellipsis and keep the full text in the tooltip.~~ → routed to TODO_LIST "daghtml improvement pass", the "Clip long daghtml labels" row
29. ~~Node search / filter box for graphs over ~50 nodes.~~ → routed to TODO_LIST "daghtml improvement pass", the "daghtml node search / filter box" row
30. ~~Export current view box state so a host can deep-link to a zoomed region.~~ → routed to TODO_LIST "daghtml improvement pass", the "Export current view-box state" row
31. ~~Empty-state panel: accept a custom hint via an option.~~ → routed to TODO_LIST "daghtml improvement pass", the "Empty-state panel" row
32. ~~Empty-state panel: accept a custom hint via an option.~~ **NOT-DO — exact duplicate of item 31 (same text).**
33. ~~`GraphHTML` docs: spell out the host's CSP needs (`script-src 'unsafe-inline'`~~ → routed to TODO_LIST "Release engineering (from the 2026-10-19 v0.38.6 release)", the "daghtml `WithNonce` (issue #35)" row
    or a nonce path).
34. ~~Nonce-based CSP variant so full pages can drop `'unsafe-inline'`.~~ → routed to TODO_LIST "Release engineering (from the 2026-10-19 v0.38.6 release)", the "daghtml `WithNonce` (issue #35)" row**
35. ~~Print stylesheet (the fixed-height container clips on paper).~~ → routed to TODO_LIST "daghtml improvement pass", the "daghtml print stylesheet" row
36. ~~High-contrast theme check for `--border-active` arrows on `--bg-elevated`.~~ → routed to TODO_LIST "daghtml improvement pass", the "daghtml CSS" row
37. ~~Pinch-zoom centring bug: two-finger zoom scales around the view-box centre,~~ → routed to TODO_LIST "daghtml improvement pass", the "Pinch-zoom centring bug" row
    not the gesture midpoint.
38. ~~`touchend` does not re-arm single-finger pan when one finger lifts.~~ → routed to TODO_LIST "daghtml improvement pass", the "`touchend` does not re-arm single-finger pan" row
39. ~~Document the layout constants and what each tunes.~~ → routed to TODO_LIST "daghtml improvement pass", the "Document the daghtml layout constants" row
40. ~~Bench the layout on a 1,000-node graph (`countCrossings` is O(E^2) per layer).~~ → routed to TODO_LIST "daghtml improvement pass", the "Bench the daghtml layout on a 1,000-node graph" row
41. ~~Make barycenter pass count adaptive to graph size.~~ → routed to TODO_LIST "daghtml improvement pass", the "Make the barycenter pass count adaptive" row
42. ~~Website page for daghtml with a live demo.~~ → routed to TODO_LIST "daghtml improvement pass", the "Website page for daghtml with a live demo" row
43. ~~Wire daghtml into `nom`/`tui` as the ROADMAP "Live daghtml view".~~ → routed to TODO_LIST "daghtml improvement pass", the "Wire daghtml into `nom`/`tui`" row
44. ~~Release checklist: confirm Node is present on CI runners, else the harness~~ → routed to TODO_LIST "daghtml improvement pass", the "`TestGraphJS` Node-exec harness in CI" row
    silently skips.
45. ~~ROADMAP entry for a daglib/ELK-quality layout if graphs keep growing.~~ done (2026-12-17: the ROADMAP Architecture section carries the daglib/ELK-quality idea)
46. ~~Remove the duplicated `reach` logic once nom's DAG reader is shared.~~ → routed to TODO_LIST "daghtml improvement pass", the "Wire daghtml into `nom`/`tui`" row (the shared DAG reader lands with it)
47. ~~Add an `examples/daghtml` runnable example.~~ → routed to TODO_LIST "daghtml improvement pass", the "Add an `examples/daghtml` runnable example" row
48. ~~Check `website/` for a stale description of daghtml.~~ → routed to TODO_LIST "daghtml improvement pass", the "Website page for daghtml with a live demo" row
49. ~~Delete the `/tmp/graph.test.bak` scratch copies (outside the repo).~~ **NOT-DO — scratch file /tmp/graph.test.bak no longer exists (checked 2026-12-17; /tmp was wiped mid-day 2026-12-11 per fleet record).**

(Items 30 and 31 are duplicates; the list was not pruned. 48 entries stand.)

## g) Questions I can not answer myself

1. **Is Node available on the CI runners?** If not, the JS harness silently skips
   there and only runs locally. Should CI install Node, or is local-only
   coverage acceptable?
2. **Should `Render` ever fail on bad data?** Today unknown edges are dropped
   silently. I plan to keep that and add an opt-in `Validate()`. Do you want
   `Render` to return an error instead (a breaking change for a `v0.x` module)?
3. **Light theme: auto only, or forced?** I plan to follow
   `prefers-color-scheme` with no option. Hosts embedding `GraphHTML` on a
   dark page while the OS is light would get light variables on `:root`. Is
   that acceptable, or should `StyleSheet()` stop defining `:root` variables?
