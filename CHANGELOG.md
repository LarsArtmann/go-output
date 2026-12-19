# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/).

## [Unreleased]

### Fixed

- **A release never redeployed the website.** `website.yml`'s deploy job
  skipped every tag release: inside the called workflow the event is the
  caller's `push` and the ref is the tag, which the deploy condition did not
  admit (v0.39.1, run 50491122543). The condition now admits `refs/tags/v*`.

- **The release gates could not see the `d2` module's pins.**
  `scripts/bump-sibling-pins.sh`, `scripts/pre-tag-check.sh` and
  `scripts/verify-consumer-build.sh` shared a pattern whose module class had
  no digit, so a `d2` pin was never bumped and never checked: v0.39.1 was
  tagged with `examples/` and `integration/` (not published) still pinning
  `d2` at v0.39.0 while both gates passed. The pattern lives in
  `scripts/lib/sibling-pins.sh` now, reads any module name, any whitespace
  and single-line `require` entries, and every script self-tests it first.

### Changed

- The v0.39.0 known-issue notes are gone from the README and the installation
  page: v0.39.1 repairs the consumer build (#56).

## [v0.39.1] - 2026-12-19

Repair release for v0.39.0 (#56): every sub-module now pins its siblings at
v0.39.1, so `go get github.com/larsartmann/go-output/<module>@v0.39.1` compiles
for consumers again without pinning the root module by hand. The additive work
listed under Added ships with it.

### Added

- **Typed cells: numbers stay numbers (#15, the v0.x scope of ADR 0015)** —
  `output.TextCell(s)` and `output.NumberCell(f)` reach a table through
  `Table.AddRowCells([]Cell)`, `Table.AddRowCellsChecked`, or
  `TableBuilder.AddRowCells(...)`. The JSON, YAML, TOML and JSONL formats emit
  the value (`"Seconds": 2.1`, not `"2.1"`); every tabular format shows the
  cell's shortest decimal text and is untouched. `Table.Rows` remains public
  and the source of truth: a row edited through `Rows` renders as text again
  instead of disagreeing with its cells. Tables built from strings alone
  produce byte-identical output to before. The v1 step (`Rows` becomes
  `[][]Cell`) stays deferred.
- **`daghtml.WithScriptSrc(url)` (#35)** — the graph section references an
  external copy of `daghtml.Script()` instead of inlining its ~31 KB; the
  JSON data block and the init call stay with the section, and the page policy
  of `daghtml.Render` allows the same origin for the reference.
- **Unsupported-format errors name the fix (#36)** — `output.RenderTable`
  without the activating import now answers `render table data: format "json"
  is not activated: import "github.com/larsartmann/go-output/serialization" to
  register its renderer` instead of `format "json" not supported`. The static
  table behind it is exported as `output.ActivatingModule(format)`.
- **Docs-as-code drift guard** — `docs_drift_test.go` and
  `format_module_registration_test.go` in root pin the README, website and
  architecture-doc shape matrices (module and shape columns) to the registry,
  the activation table behind the unsupported-format error to the real
  `Register*` call sites, and every documented Go version to `go.mod`.

### Fixed

- **`daghtml` rejects malformed nonces (#35)** — `WithNonce` accepted any
  string; a value outside the CSP nonce grammar (letters, digits, `+ / - _`,
  at most two trailing `=`), the empty string included, made the browser drop
  the policy silently. It now returns `*InvalidOptionError`. The package
  documentation gained the Content-Security-Policy and static-asset sections
  the issue asked for.
- **`go.work.example` declared `go 1.26.4`** — Go rejected the workspace that
  `nix run .#setup-workspace` generates ("module . requires go >= 1.27, but
  go.work lists go 1.26.4"), so the documented onboarding path was broken.
- **Documentation caught up with the code (#31, #36)** — README, website and
  CONTRIBUTING state Go 1.27 (not 1.26), describe sub-modules as plain
  `go get` dependencies that activate their formats on import (the website
  still called them "not independently `go get`-able"), and the README and
  website format tables list `serialization`, `markdown` and `tree` as the
  modules behind json/yaml/toml, markdown and tree. `GOEXPERIMENT=jsonv2` is
  no longer documented as required: `encoding/json/v2` is on by default in
  Go 1.27. `docs/FORMAT_ARCHITECTURE.md` lost its pre-rename identifiers
  (`TableData`, `RenderTableData`, `RenderAnyData`, `GraphRendererState`, ...)
  and two false claims (root owning the markdown and tree formats; `nom/`
  not depending on root); its shape matrix is now checked by
  `TestDocs_ArchitectureShapeMatrixMatchesRegistry`.
- **Website deploy repaired** — the 2026-12-18 repair pass bumped the
  website's `typescript` to 7.1.2, and `astro check` rejects TypeScript 7, so
  three `Website` workflow runs failed and nothing deployed after the v0.39.0
  release commit. Re-pinned `typescript` 6.0.3 with pnpm (lockfile updated,
  the 22 `typescript@7.1.2` release-age exclusions removed from
  `pnpm-workspace.yaml`); frozen install, build and typecheck are green.

### Changed

- **Release integrity: sibling pins are bumped before tagging** — the
  published v0.39.0 sub-modules still pin their siblings at v0.38.7 (`d2`
  even at two sentinel versions), so `go get .../d2`, `/markdown`, `/table`
  and `/tui@v0.39.0` does not compile for consumers that do not pin the root
  module too. Three script changes close the gap: `scripts/bump-sibling-pins.sh
  vX.Y.Z` (new), a sibling-pin check in `scripts/pre-tag-check.sh vX.Y.Z` that
  refuses any pin differing from the release version, and
  `scripts/verify-consumer-build.sh vX.Y.Z` (new), which after the push runs
  `go get` and compiles every published module from a scratch consumer.
  `scripts/tag-release.sh` now passes the version to the pre-tag check, so
  the CI-green and pin gates also run on the primary tagging path.
- **Repository tooling applies its recorded policies** — `dprint.json` no
  longer formats `docs/planning/**` (the markdown plugin rebuilds tables and
  deleted the verdict cells of the v0.30.0 execution plan four times);
  `.buildflow.yml` sets `max_file_size: 800` and `.buildflow-baseline.json`
  accepts the file-size rule, so the findings gate applies the 800-line
  warn-only policy instead of the 350-line error default; `lychee.toml`
  excludes `docs/brainstorming/archived` from the link check; the
  `tailwind-build` step is skipped and the unused
  `website/src/styles/global.out.css` artifact is removed (the site compiles
  Tailwind through `@tailwindcss/vite`; the step rewrote the file on every
  run and `prettier-format` expanded it on the next format pass); the
  `pnpm-update` step is skipped because every automated repair pass bumped
  the website's `typescript` to 7 and turned the `Website` deploy red (three
  times between 2026-12-18 and 2026-12-19). Website dependency updates go
  through Dependabot pull requests instead.

## [v0.39.0] - 2026-12-18

### Added

- **daghtml improvement pass** — the interrupted 2026-12-01 pass is complete:
  - `DAG.Validate() []Issue` reports the structural problems the renderer
    silently tolerates (duplicate node IDs, unknown endpoints, self-loops,
    duplicate edges), and `WithFindingsNotice(true)` surfaces them in the
    page.
  - Options API: `WithDirection` (`down`/`right`/`left`/`up`, with RL/BT
    coordinate mirroring in the layout engine), `WithEdgeLabels` (visible
    edge-label text with a stroke halo), `WithLegend` (+`LegendEntry`),
    `WithNonce` (nonce-based CSP instead of `'unsafe-inline'`),
    `WithEmptyHint`, `WithSearchable` (filter box), and a typed
    `*InvalidOptionError` for nonsensical combinations (non-positive height,
    empty or colliding container/data IDs, unknown direction) following the
    ADR 013 error contract.
  - Interaction: two-finger pinch now zooms around the gesture midpoint
    (not the view-box centre); lifting one finger from a pinch re-arms
    single-finger pan; keyboard `+`/`-` zoom, arrow-key panning, and
    arrow-key spatial navigation between nodes announce through a new
    `aria-live` region.
  - Layout: the barycenter pass count adapts to graph size (2 sweeps above
    300 nodes / 800 edges, 4 below), and node labels wider than their box
    are measured with `getComputedTextLength` and clipped to an ellipsis
    with the full text kept in the tooltip.
  - Theming: a `prefers-color-scheme: light` palette and a print
    stylesheet (the fixed-height container no longer clips on paper).
  - The view-box is deep-linked into the URL hash and restored on load.
  - Tests: `FuzzDagToJSON` (hostile labels must never emit a raw `<`),
    a Node-exec harness (`TestGraphJS`) running all embedded-JS suites in
    CI, a 1,000-node layout bench (~57 ms in Node), and the two misleading
    test names renamed to what they assert.
- **JSONL unknown-data rendering (#40)** — `output.RenderUnknown` now serves
  `jsonl` alongside `json`/`yaml`/`toml`: a typed slice renders as one JSON
  object per line, any other value as a single line, with deterministic map
  keys and no indentation. Registered by the `serialization` module's
  `init()`, same activation model as its three siblings.
- **Per-column alignment through dispatch: `RenderOptions.Alignments` (#39)** —
  root gains an `Alignment` enum (`AlignLeft`/`AlignRight`/`AlignCenter`, with
  `String`/`IsValid`/`*InvalidAlignmentError` following the ADR 013 error
  contract) and `RenderOptions.Alignments []Alignment`. The `table` marshaler
  honors it via lipgloss cell alignment; the `markdown` marshaler loops it
  into the existing separator markers. Entry *i* applies to column *i*; a
  nil slice keeps output byte-identical. `markdown.Alignment` is now an alias
  of the root enum, and the markdown CQRS path gained
  `WithAlignments(...)`.

### Fixed

- **Markdown separator rows now span the full cell width (#41)** — the
  separator row wrote `width+1` dashes per column while every content cell
  occupies `width+2` between the pipes, so left-aligned (default) columns ended
  one character short and center-aligned columns ran one over. Dashes are now
  sized to the cell (`width+2` minus the alignment markers), lining the
  separator up exactly with the header/data rows for all three alignments.

## [0.38.7] - 2026-10-19

### Fixed

- **The `daghtml` coverage gate is satisfied at the tag level** — the `Write`
  test added after v0.38.6 lifted statement coverage from 77.2% to 87.7%, so this
  release's own `Build & Test` check is green. v0.38.6's run stays red forever:
  a tag's workflow file is frozen at the tagged commit, and that commit predates
  the test.
- **The website builds and deploys again** — `website/package.json` pinned
  `typescript 7.0.2`, which `astro check` rejects outright ("does not currently
  support TypeScript 7.0"), so every `Website` run failed before deploying and no
  tag could redeploy the site. The documented `6.0.3` pin is restored and the
  lockfile re-locked; `pnpm run typecheck` (0 errors, 32 files), `pnpm run build`,
  and the deploy are all green.

### Changed

- **Release documentation carries the tag-push limit** — GitHub creates no tag
  events when a single push contains more than three tags, so pushing the whole
  17-tag family silently skips `release.yml`: no GitHub Release, no website
  redeploy (v0.38.6 hit this). `scripts/tag-release.sh` now prints a
  root-tag-first sequence, `AGENTS.md` records the limitation and the recovery,
  and `TODO_LIST.md` gains a release-engineering section for the remaining gaps
  (coverage/CI-green preconditions, benchmarks, an opt-in `--push`).
- **`SECURITY.md` names the supported version** — the table still pointed at a
  v0.38.4 sub-module tag; it now tracks the root release.

## [0.38.6] - 2026-10-19

### Added

- **`daghtml.Edge` carries relationship labels** — the edge model gains an
  optional `Label` field. The interactive renderer shows the label as the
  edge's SVG `<title>` tooltip on hover and sets `data-label` on the edge group
  (so hosts can style labelled edges), which means relationship text such as
  "founder" or "works for" is discoverable without cluttering the layered
  layout. Fields that are empty are omitted from the JSON data island, so
  existing unlabelled DAGs serialize unchanged.

- **`daghtml` is now covered by CI** — the module was missing from the
  build/test/coverage/tidy/govulncheck lists, so the renderer's golden tests
  never ran in Actions. It joins all five lists; a new `Write` test (the only
  uncovered entry point) takes its statement coverage from 77.2% to 87.7%.

  Note: the `v0.38.6` tag predates that test, and a tag's workflow file is frozen
  at the tagged commit, so its own `Build & Test` run still reports 77.2% and
  trips the new 80% gate. `master` is green.

### Fixed

- **CI lint is green again** — the workflow pinned golangci-lint v2.12, built
  with Go 1.26, which refuses the repo's Go 1.27 target ("the Go language
  version used to build golangci-lint is lower than the targeted Go version"),
  and the `exhaustruct_v5` migration had renamed only one of the five exclusion
  lists that still named the retired `exhaustruct` linter, so its suppressions
  stopped applying. The pin moves to v2.14.0 and every exclusion list now names
  `exhaustruct_v5`.
- **govulncheck runs on the patched toolchain** — the dev shell ships Go 1.27.0,
  whose `html/template` carries GO-2026-6599 and GO-2026-6600 (both fixed in
  go1.27.2), and `daghtml` is the module that calls `template.Execute`. CI and
  the release workflow now pin `GOTOOLCHAIN=go1.27.2`, so the vulnerability scan
  and the shipped binaries use the fixed standard library.

## [0.38.5] - 2026-10-14

### Fixed

- `d2` module's internal requires now track the same generation as the root
  tag (were pinned two generations back at v0.38.3, the NX7 WIP). No behavior
  change; root delta since v0.38.4 is whitespace-only in ids.go.

## [0.38.4] - 2026-10-05

### Fixed

- **Reverted the `Name()` methods a `brandid-lint -fix` pass added to the six
  ID/label brands** — they silently changed `String()` from the raw value to a
  `Name:value` prefix, which corrupted nom's `ParallelismStats` (tree nodes are
  keyed by `ID.String()`) and would have prefixed every rendered label and map
  key. The deliberate unnamed-brand decision is recorded with
  `brandid-lint:ignore` directives instead.

### Changed

- `.golangci.yml` moved to Go 1.27 and the `exhaustruct_v5` linter.
- Sibling module pins bumped across every `go.mod`/`go.sum`; `vendorHash.nix`
  refreshed.

## [0.38.3] - 2026-10-02

### Fixed

- **go-directive poisoner remediation** — all 19 modules ship major.minor-only `go` directives again. v0.38.2 regressed to patch-form (`go 1.27.1` across the module family), so every consumer's `go mod tidy` lifted its own directive to `go 1.27.1` (MVS floor propagation; consumer evidence: go-version-auto-configure lifted `go 1.27` → `go 1.27.1` on 2026-09-30). Root was already normalized on master (2026-09-30); this release fixes the last three stragglers (`bdd`, `examples`, `integration`) and publishes the fix.
- **Sibling pins bumped to v0.38.3 inside the tagged tree** (one-time deviation from the tag-then-bump convention): v0.38.2 pins would have kept the patch-form floor alive in every submodule's dependency graph even after this release.

## [0.38.2] - 2026-09-22

### Changed

- Fleet maintenance sweep: dependency bumps and toolchain normalization across all modules (`go 1.26` → `go 1.27.1` — the latter was accidental and re-introduced the patch-form floor; corrected in 0.38.3).

## [0.38.1] - 2026-09-22

### Changed

- Fleet go-minor campaign re-tag: `go` directive normalized to minor form (`go 1.26`) across the module family so consumer `go mod tidy` stops re-poisoning directives.

## [0.38.0] - 2026-09-06

### Added

- **website** — CI/CD pipeline (`website.yml`): frozen-lockfile install → typecheck → build → HTML-validate on every `website/**` change, Firebase deploy + dual-domain smoke test on master; `release.yml` redeploys the site on every root version tag. Requires the `FIREBASE_SERVICE_ACCOUNT` repo secret.
- **website** — Fleet uptime monitor (`uptime.yml`): 30-minute availability checks across all 16 `*.lars.software` sites with a deduplicated `[uptime]` GitHub issue on failure and auto-close on recovery. The 2026-09-03 go-output outage went unnoticed for ~7 weeks — this is the systemic fix.
- **website** — `scripts/pre-deploy-check.sh` (frozen install + typecheck + build + html-validate + og-image presence) and `pnpm run verify` (same gates in one target). Full runbook in `website/README.md`.
- **ci** — Submodule auto-tagging in `release.yml`: on root `v*` tag push, automatically creates annotated `<module>/v<version>` tags for all 16 submodules (excluding `examples/` and `integration/`). Eliminates the manual submodule-tagging step that was forgotten on v0.36.0 and v0.37.0.
- **docs** — `docs/RELEASE_CHECKLIST.md`: 8-step release sequence (CHANGELOG → release-prepare commit → pre-tag-check → CI green → tag root + submodules → push → verify GitHub Release → verify `go get`), with tag convention, manual/automated paths, and recovery procedures.
- **ci** — `scripts/tag-release.sh`: full release wrapper that fetches, verifies a clean tree, runs `pre-tag-check.sh`, tags root + 16 submodules with annotated tags, and verifies tag-family parity.
- **ci** — Annotated-tag enforcement: `pre-tag-check.sh` now verifies the latest release has all annotated tags (parity check), preventing lightweight tags from shipping.
- **escape** — New shared helpers (from the 2026-08-16 full code review): `MarkdownCell` (pipe/newline/backslash), `PlantUMLID` (allowlist + `fallbackID`), `MermaidText` HTML-escaping with entity-smuggling guard, DOT graph-ID quoting (`dotGraphID`).

### Changed (from the 2026-08-16 full code review — see `docs/reviews/2026-08-16_12-15_full-code-review.html`)

- **markup** — BREAKING: `XMLWriter.WriteFooter` now takes the footer row (`WriteFooter(footer []string)`); previously `Table.Footer` was silently dropped by the streaming writer. `MarshalXMLFromTable` delegates to `WriteXML` (byte-identical by construction).
- **nom** — `ActivityCounts` gains an `Other` bucket: custom statuses registered via `RegisterStatus` now count toward `Total`/`CompletionPercent` instead of vanishing.
- **nom** — Layered-mode priority sort now shares the tree-mode `Status.Interest()` ordering (failed > running > pending > completed); was inverted so failed nodes sank below pending.

### Fixed

- **nom** — Timing-cache writes are now atomic (temp file + rename): separate subscribers default to one shared cache path, and a truncating write tore the CSV under a concurrent reader, failing its parse ("wrong number of fields"). `Flush` is also quiescent — it drains the background saver, so no async write lands after it returns (previously such late writes recreated files after test temp-dir cleanup, flaking `-race` runs).
- **security** — Mermaid label HTML injection + `#60;` entity smuggling; PlantUML dangling labeled edges + `@enduml`/newline ID injection (both convert branches); D2 constraint/style injection + option-mutation of caller diagrams; DOT graph-ID breakout; markdown cell escaping (`|` ended cells, newlines broke rows).
- **website** — go-output.lars.software served Firebase's "Site Not Found" from launch (2026-07-13) until 2026-09-03: a hand-bumped `package.json` broke the lockfile, no rebuild was possible, and the site had zero Hosting releases. Root cause fixed with exact pins (`canvaskit-wasm 0.41.1` as a direct dependency) and the new deploy pipeline; full post-mortem in `docs/status/2026-09-03_23-07_website-outage-root-cause-and-redeploy.md`.
- **website** — Restored the exact build pins (astro 7.2.1, astro-og-canvas 0.13.0, canvaskit-wasm 0.41.1, typescript 6.0.3) after a manifest bump without re-locking broke frozen-lockfile installs and left the Website workflow red.
- **website** — HTML pages were cached `max-age=3600` on the CDN: the `**/*.html` header rule never matched clean URLs. Cache-Control moved to the catch-all rule (must-revalidate), assets override with `immutable` (verified live post-deploy).
- **website** — Format Matrix page showed `d2`/`mermaid`/`dot`/`plantuml` without tree support and claimed `d2.Supports(ShapeTree) == false`; source (`RegisterFormatShapes`) says all four support tree. Module Map annotated with the test-only modules.
- **website** — Hero star widget no longer renders "1 Stars": the live count only shows at ≥10 stars, otherwise the neutral "Star on GitHub" CTA. Footer now stamps the build date (`Last deployed YYYY-MM-DD`).
- **tui** — NOM-mode mouse clicks selected the wrong node: the click formula used a stale chrome-lines constant while the rendered tree starts at a different line. `treeStartLine` is now computed from the actual layout and pinned by `TestNOMStyle_TreeStartLineMatchesRenderedLayout`.
- **nom** — Data race on `renderMode` (4 render sites read the raw field while the TUI toggles it); `Finish` nil-subscriber panic; duplicate private `formatDuration` drifted from `FormatDuration` at minute/hour boundaries.
- **serialization** — `MarshalJSON`/`JSONWriter.Encode` now pass `json.Deterministic(true)` (map keys were non-deterministic); `MarshalYAML` recovers encoder panics (chan/func input) into errors.
- **tree/markdown/nom** — Map-iteration order no longer randomizes tree metadata ordering or collapsed-layer category ordering between renders.
- **plantuml/d2/graph** — Invalid enum values (Direction, NodeShape, RankDir, Splines, LineStyle, arrows, constraints) are validated before emission instead of written raw.
- **tests** — 28 test-quality fixes: 12 integration tests that could not fail (vacuous guards, `t.Logf` assertions, swallowed setup errors, a stdlib-only "journey" test), 6 no-op `MarshalError` tests rewritten as metadata regression guards, blind sleeps replaced with the `renderNotify` determinism hook, content-based footer-bold assertion replacing footerRowIndex-derived expectations, per-test cache isolation.
- **examples** — Migrated the flagship basic/diagram_export examples from legacy renderer structs to the CQRS API; `tui_progress` now demonstrates the full reporter lifecycle including `Stop()` and a real NOM-mode event feed; `RenderAndPrint` no longer prints a spurious blank line for `\n`-terminated payloads.
- **docs** — `nom/doc.go` described the deleted shared-pointer concurrency model and pointer event syntax (now the v0.22 snapshot model with sealed value events); daghtml duplicate-ID comment told the opposite of the truth; AGENTS.md/README still documented the v0.0.0-sentinel versioning model abandoned in `d16650b` (now documents released pins + replace).
- **go.mod** — Restored the Pattern B model fleet-wide: all 14 module `go.mod` files that had drifted back to `v0.0.0-…` sentinel requires (after `d16650b` bumped them) now pin `v0.37.0` again; `go mod tidy` across all 19 modules preserves the pins. Root's `testhelpers` pin was never bumped and is included.
- **tests** — `daghtml` golden file regenerated after the font-stack change in the `30e6331` formatting sweep left `TestGolden_Render_SimpleDAG` failing.
- **release** — v0.37.0 root tag converted from lightweight to annotated (matching v0.34.0/v0.35.0 convention). 16 missing submodule tags created for v0.37.0 with full parity verification against v0.36.0.

## [0.37.0] - 2026-08-04

### Fixed

- **tui** — Fix teatest E2E test deadlock in CI: two root causes fixed. (1) `waitForVisible` (used by 5 tests) still called `teatest.WaitFor`, which internally uses `io.ReadAll` — this blocks indefinitely when the program's tick loop writes continuously (the output buffer never empties long enough for EOF). Replaced with the existing `pollTeatestOutput` bounded-read helper. (2) Test cleanup called only `tm.Quit()` (fire-and-forget) without `tm.WaitFinished()`, leaking the program goroutine. Added `WaitFinished` with a 3-second timeout to the cleanup. All 10 teatest tests now pass under `-race` in 2 seconds (was a 600-second hang).
- **ci** — Fix art-dupl CI installation: the generated file `report_templ.go` was globally gitignored (`*_templ.go` in `~/.config/git/ignore`), so all released versions (v0.5.0–v0.6.1) shipped without it, making `go install @version` fail with undefined symbols. Fixed at the source (art-dupl repo): force-added the generated file, removed the gitignore rule, tagged **v0.6.2**. Pinned CI to `@v0.6.2`.
- **ci** — Pin all GitHub Actions to commit SHAs (checkout, setup-go, golangci-lint-action, softprops/action-gh-release) for supply-chain security.
- **ci** — Bump all GitHub Actions to Node.js 24-compatible majors (checkout v4→v7, setup-go v5→v7, golangci-lint-action v7→v9, action-gh-release v1→v3) to eliminate Node.js 20 deprecation warnings.
- **ci** — Add `-timeout 120s` to all test steps (ci.yml + release.yml) to fail fast on deadlocks instead of hitting the 10-minute default.
- **ci** — Lower art-dupl threshold from t=50 to t=4 (the production dedup gate per ADR 008) for meaningful duplication detection.
- **go.mod** — Retract v0.34.0 (stale tag drift: sibling dep versions misaligned at tag time, superseded by v0.35.0 same day).
- **website** — Fix 10 dependabot vulnerabilities (0 remaining): astro v6→v7.1.6 (XSS fixes), starlight v0.39→v0.41, vite v7→v8 (removed stale override), esbuild pinned to 0.28.1, fast-uri 3.1.5, postcss 8.5.25.
- **tui** — `BubbleTeaProgressReporter.Stop()` now calls `nomSubscriber.Flush()` before the quit signal, ensuring timing-cache data is persisted to disk on clean shutdown.
- **docs** — Fixed stale ADR reference in AGENTS.md (`ADR 0011` → `ADR 014`) and updated d2 error-system description (sentinels → typed structs).
- **graph/d2/tree** — Added happy-path `err == nil` tests for `WriteMermaid`, `WriteGraph`, `Write` (d2), and `WriteMarkdown` — closing the last CQRS test coverage gaps. All 14 `WriteXxx` functions now have happy-path coverage.
- **docs** — Converted 39 historical report annotations from hidden bottom-of-file appendices to visible top-of-file banners (28 markdown files: `> **Resolved:**` blockquotes; 10 HTML files: colored `<div>` banners after `<body>`).
- **nom** — Fixed lint findings in `tree_render.go` and `tree_root_priority_test.go` (exhaustive switch, makezero, whitespace) from unpushed feature commits.
- **d2** — Extracted generic `assertWrappedTypedError[T error]` test helper to reduce cognitive complexity in `error_contract_test.go` (48 → under 30).

### Changed

- **d2** — Migrated 5 sentinel errors (`ErrInvalidDirection`, `ErrInvalidNodeShape`, `ErrInvalidArrowType`, `ErrInvalidConstraint`, `ErrInvalidTextTransform`) to typed error structs (`*InvalidDirectionError`, `*InvalidNodeShapeError`, `*InvalidArrowTypeError`, `*InvalidConstraintError`, `*InvalidTextTransformError`) matching the root/graph/nom pattern. Each carries `Value` + `Allowed` fields, extractable via `errors.AsType[*T]`. Added `AllDirections()`, `AllNodeShapes()`, `AllArrowTypes()`, `AllTextTransforms()` functions.

### Added

- **nom** — Root prioritization and partial phase collapse under viewport pressure. Root nodes are now sorted by display priority (failed > running > pending > completed, longer-elapsed first) so running steps stay at the top even when many completed roots exist. Phases with 4+ children that cannot fit in the remaining viewport collapse into a progress summary line (e.g. `⟳ golangci-lint 12/30`) instead of monopolizing the viewport.
- **integration** — Cross-module error integration test (`cross_module_error_test.go`) verifying `errors.Is` and `errors.AsType` work across module boundaries: root sentinels through dispatch, root typed errors, d2+graph typed errors, error distinctness, and deep wrapping preservation.

## [0.36.0] - 2026-08-03

### Added

- **output** — Three-tier error system: exported sentinel errors `ErrColumnMismatch` and `ErrNilRow` (previously unexported `errColumnMismatch`/`errNilRow`) so consumers can match validation failures via `errors.Is`. The doc comment on `AddRowChecked` documented them as exported — now they actually are.
- **output** — Exported `AllColorModes` (was `colorModeValues`) and `AllNodeShapes` (was `nodeShapeValues`) for programmatic enumeration and typed-error `Allowed` population.
- **graph** — Exported `AllRankDirs` (was `rankDirValues`) and `AllSplineStyles` (was `splineStyleValues`); extended DOT graph rendering with color and enum support.
- **output/graph/nom** — All typed error structs (`InvalidColorModeError`, `InvalidNodeShapeError`, `InvalidLineStyleError`, `InvalidRankDirError`, `InvalidSplineStyleError`, `InvalidActivityStatusError`, `InvalidActivityKindError`) now carry `Allowed` fields populated dynamically from their respective `All*` slices.
- **output/graph/d2/nom** — Error contract tests verifying `errors.Is` sentinel matching through wrapping and `errors.AsType[*T]` typed-error field extraction.
- **docs** — `docs/ERROR_SYSTEM.md` (consumer-facing error reference) and ADR 013 (`docs/adr/0013-error-system-design.md`).

### Changed

- **output/graph/nom** — Hardcoded allowed-value string literals in error messages (e.g. `"TB, LR, BT, RL"`, `"ortho, spline, ..."`) replaced with dynamic formatting from the `Allowed` slice to prevent drift between the error message and the actual set of valid values.
- **output** — Migrated the sole `errors.As` call to Go 1.26's generic `errors.AsType[*T]` in `render_registry_test.go`.
- **all modules** — Refreshed Go module dependencies across all 19 modules.

### Fixed

- **nom** — Prevent tree re-printing on every tick in plainText (CI/non-TTY) mode. Live elapsed-time values on running step labels (e.g. `nix-build 12.3s`) changed every second, causing the full tree to be re-appended on each `Draw()` tick. Timing values are now stripped before diffing so only structural changes (step started/completed/failed) trigger a tree reprint.
- **output** — `InvalidNodeShapeError` message corrected from "invalid graph shape" to "invalid node shape".
- **output** — `ErrColumnMismatch` error message corrected from "footer column count does not match headers" to "column count does not match headers" (applies to both rows and footers, not just footers).

## [0.35.0] - 2026-07-27

### Changed

- **all modules** — Aligned all internal sibling dependency versions to `v0.34.0` (the version label, not code — `v0.34.0` and `v0.35.0` are code-identical for sub-modules). `go-branded-id` bumped from `v0.3.3` to `v0.4.0` (same commit, re-tagged — zero code change). `testhelpers` bumped from `v0.32.0` to `v0.34.0`. Supersedes `v0.34.0` which was tagged before these version-alignments landed.

## [0.34.0] - 2026-07-27

### Fixed

- **release** — Retracted two bogus git tags (`v0.32.1`, `v0.33.0`) that were pushed on 2026-07-27 but mistakenly pointed at a stale June commit (`194441b`, "chore: prepare v0.9.0 release") instead of current code. The `retract` directives in `go.mod` poison the Go module proxy cache so consumers can no longer resolve them via `go get`. Both tags were also deleted from `origin`. `v0.34.0` is the first valid release after `v0.32.0`.

### Changed

- **output** — `go-branded-id` bumped to `v0.3.3`, which removed the runtime brand-name visibility system (`BrandNamer`, `BrandName[B]()`, `valueString()`). Branded IDs are now compile-time-only phantom types. **Functional impact on go-output: none** — production code uses branded IDs purely for type safety, never parsing the `"Brand:value"` prefix. The only observable change is the `%#v` debug representation (`id(test-id)` instead of `id.output.GraphNodeIDBrand(test-id)`), covered by `TestBrandedIDFormat`.
- **all modules** — Refreshed Go module dependencies across all 19 modules for consistency and reproducibility.

## [0.32.0] - 2026-07-26

### Added

- **d2/graph/nom** — Unified activity rendering across the three primary output backends (D2 diagrams, DOT/Mermaid graphs, and NOM nominal output) through a consistent CQRS command/query handler interface.
- **output** — New shared render/write helpers that collapse per-module boilerplate: `WriteRenderedFrom` / `WriteRenderedRawFrom` (adapt a `Render() (string, error)` into a streaming write with trailing-newline control).

### Changed

- **graph/d2/plantuml** — Standardized the CQRS read/write separation across all diagram format converters (DOT, Mermaid, PlantUML, D2) behind a single conversion interface, removing duplicated conversion logic.
- **serialization/markdown** — Standardized output handling across all formats; extracted `serialization.renderUnknown` (shared body of the JSON/TOML/YAML unknown renderers) and rewired `markdown/registry.go` to dispatch through `output.WriteRendered`.
- **tui** — Enhanced markdown rendering integration with the TUI model and expanded test coverage; centralized accepted-update timestamping so progress and step handlers cannot drift.
- **nom** — Modernized benchmarks to `b.Loop()` and removed the dead `stripOutput` helper.
- **all modules** — Deduplication sweep tightened: strict type-aware `art-dupl -t 2` reduced from 18 to 16 groups, and `t=1` from 29 to 24 groups. All remaining groups are documented minimum Go idioms, module-boundary contracts, or self-contained examples.

### Build

- **all modules** — Bumped Go toolchain to 1.26.5 and refreshed Go module dependencies + Nix flake lock.

## [0.31.1] - 2026-07-23

### Fixed

- **d2/graph (dot)** — Quote diagram values containing special characters to prevent malformed syntax errors.

### Changed

- **all modules** — Deduplication closure sweep: `art-dupl -t 4` clones reduced to **zero** and `t=3` clones from 15 to 3 (all remaining are minimum idiomatic patterns). Extracted shared helpers into root and sub-modules: `output.WriteRendered` / `WriteRenderedRaw` / `RenderFromWrite` / `MarshalViaRenderer`, `output.ColorConfig` + `DefaultColorConfig()`, `output.WriteRenderedFrom` / `WriteRenderedRawFrom`, `output.NewTableWithRow`, `serialization.stringFromBytes`, `markup.writeBytes`, `nom.withLockedActivity`, and `escape.ANSIReturn` / `ANSIBold` / `ANSIDim`.
- **nom** — Expanded inline-renderer summary test coverage.

## [0.31.0] - 2026-07-16

### Added

- **nom** — Colored status bar with visual hierarchy and a compact parallelism meter (`parallel: N/M possible`) in the inline renderer summary.
- **docs** — Launched the public documentation website at go-output.lars.software.

### Changed

- **all modules** — Migrated all sibling go-output dependencies to Pattern B sentinel versions (`v0.0.0-00010101000000-000000000000` + `replace => ../path`), eliminating sibling version-pin maintenance.
- **ci** — Added `GOEXPERIMENT=jsonv2` to the CI configuration.

## [0.30.4] - 2026-07-12

### Fixed

- **all modules** — Fixed internal version references for Go module proxy resolution.

## [0.30.3] - 2026-07-12

### Fixed

- **all modules** — Replaced zero pseudo-versions with real published versions in all go.mod files and used v0.30.3 consistently for internal go-output dependencies.

## [0.30.2] - 2026-07-11

### Fixed

- **nom** — Fixed output spam in CI/non-TTY mode: tree diffing is now
  separated from the summary bar so the volatile elapsed timer no longer
  causes the entire tree to be re-appended on every tick when the tree
  state hasn't changed.
- **nom** — Extracted `handleNoTree` from `Draw()` to resolve cyclop
  complexity lint failure (14 → 10).

### Changed

- **serialization/daghtml/integration** — Migrated from `encoding/json` v1
  to `encoding/json/v2` + `encoding/json/jsontext`. Output is byte-for-byte
  identical (verified by golden tests). Requires `GOEXPERIMENT=jsonv2`.
- **all modules** — Migrated sibling deps to Pattern B sentinel versions
  (`v0.0.0-00010101000000-000000000000` + `replace`) for consistent
  local development.
- **all modules** — Updated `golang.org/x/sys`, `golang.org/x/term`,
  `golang.org/x/sync` to latest patch versions.
- **flake.nix** — Cleaned up `lib` alias usage throughout.

## [0.30.1] - 2026-07-06

### Fixed

- **all modules** — Replaced Pattern B sentinel versions with real published
  versions for external consumption (quick-fix revert of v0.30.0's sentinel
  migration, later re-done properly in v0.30.2).

## [0.30.0] - 2026-07-06 (Breaking Changes)

### Breaking — Deletions (B1-B10)

- **nom** — Deleted `NOMStyleSubscriber` type alias (use `NOMSubscriber`).
- **nom** — Deleted `NewNOMStyleSubscriber()` (use `NewNOMSubscriber()`).
- **nom** — Deleted `GetDependencyTree()` (use `DependencyTree()`).
- **nom** — Deleted `ErrActivityNotFound` (use `GetNode(id) == nil` check).
- **nom** — Deleted `TimingFormat` constant (use `FormatDuration()`).
- **nom** — Deleted `Activity.IsPhase()` (use `ActivitySnapshot.IsPhase()`).
- **output** — Deleted `EdgeStyle.ArrowHead` + `.ArrowTail` (never read by renderers).
- **output** — Deleted `NodeShapeRect` (use `NodeShapeBox`). `ParseNodeShape("rect")` now returns error.
- **output** — Deleted `StreamingRendererFromRenderer()` (use `RendererAsWriter()`).
- **nom** — Deleted `msgNoActivitiesToDisplay` unexported alias (use `MsgNoActivities`).
- **nom** — Completed status shape changed from `NodeShapeBox` (was `NodeShapeRect`) to `NodeShapeHexagon` for visual distinctness.

### Breaking — Renames

- **output** — `TableData` → `Table` (~647 references across all 19 modules).
- **output** — `TableDataStore` → `TableStore`.
- **output** — `TableDataRenderer` (function type) → `TableMarshaler`.
- **output** — `RenderTableData()` → `RenderTable()`.
- **output** — `RegisterTableDataRenderer()` → `RegisterTableMarshaler()`.
- **output** — `AnyDataRenderer` → `UnknownRenderer`.
- **output** — `RenderAnyData()` → `RenderUnknown()`.
- **output** — `GraphStyle` → `NodeStyle` (styles individual nodes, not the graph).
- **output** — `GraphRendererState` → `GraphBuilder` (write-side builder, not "state").
- **output** — `TreeOutputRenderer` → `TreeRenderer`.
- **nom** — `ActivityStatus.GraphStyle()` → `ActivityStatus.NodeStyle()`.
- **graph/d2/plantuml/markdown/tree** — All `XxxFromTableData()` → `NewXxxFromTable()`.
- **graph/d2/plantuml** — All `XxxFromTree()` → `NewXxxFromTree()`.
- **markdown** — `NewMarkdownTableFromData()` → `NewMarkdownTableFromTable()`.
- **d2** — Dropped `D2` prefix from ALL exported types: `D2NodeStyle` → `NodeStyle`, `D2Diagram` → `Diagram`, `D2Node` → `Node`, `D2Edge` → `Edge`, `D2Direction` → `Direction`, etc. (~120 references).
- **d2** — Renamed constructors: `NewD2Diagram()` → `NewDiagram()`, etc.
- **d2** — Renamed methods: `SetD2Direction()` → `SetDirection()`, `ParseD2*()` → `Parse*()`.
- **d2** — Renamed errors: `ErrInvalidD2*` → `ErrInvalid*`.
- **d2** — Renamed constants: `D2ShapeRectangle` → `ShapeRectangle`, `D2DirRight` → `DirRight`, etc.

### Fixed — Concurrency (P0)

- **nom** — Fixed `r.appName` data race in `RenderCompletion` (read `appName`
  without lock; now uses `snapshotConfig()`).
- **nom** — Fixed `renderNotify` data race in `renderAndNotify` (read channel
  without lock; now guarded by `tickMu.RLock`).
- **nom** — Fixed `showParallelism` unlocked read in summary bar (documented
  as immutable-after-construction).
- **nom** — Removed disk I/O from under `ns.mu` write lock in
  `handleWorkflowStarted` and `handleWorkflowFinished` (TimingCache has its
  own internal locking).
- **nom** — Fixed latent ghost-line bug in `buildLogAndTreeOutput`: when the
  tree shrank AND there were pending log lines, leftover lines from the
  taller previous frame were not wiped. Now mirrors `buildRedrawOutput`'s
  cleanup logic using `physicalLines`.
- **nom** — Replaced unbounded per-call goroutine spawning in
  `TimingCache.Record()` with a single background saver goroutine + buffered
  channel (coalesces rapid Records). Eliminates goroutine leak (C4).
- **nom** — Replaced `log.Printf` error swallowing in async cache save with
  stored `saveErr` returned by new `Flush()` method.
- **nom** — Added `Flush()` to `TimingCache` and `NOMSubscriber` for
  clean shutdown that drains pending saves.

### Changed — Architecture (P0/P5)

- **nom** — Decomposed `Draw()` (cyclop 20 → under 10) into three focused
  methods: `Draw()`, `drawPlainText()`, `drawInline()`. Resolves the only
  lint failure.
- **nom** — `Build()` now returns `ErrCycleDetected` when the dependency
  graph contains a cycle (previously always returned nil).
- **nom** — `write()` now tracks consecutive I/O errors and silently no-ops
  after `maxConsecutiveWriteErrors` (10) to avoid spinning on broken pipes.
- **d2** — `D2NodeStyle.TextTransform` changed from `string` to typed
  `D2TextTransform` enum with `ParseD2TextTransform`/`IsValid`/
  `AllowedValues` (type-safe, prevents invalid values at compile time).

### Added

- **nom** — `MsgNoActivities` exported constant (single source of truth for
  the empty-tree message; tui now imports it instead of duplicating).
- **nom** — `NOMSubscriber` type alias and `NewNOMSubscriber` constructor.
- **nom** — Race test for `RenderCompletion` vs concurrent config setters.
- **nom** — End-to-end test proving `RegisterStatus()` custom statuses
  render correctly through the snapshot pipeline.
- **nom** — Smoke tests for `ThemeNord` and `ThemeMonochrome` presets.
- **d2** — `D2TextTransform` enum type with parse/validate/allowed-values.

### Added — CQRS Architecture

- **output** — `TableBuilder`: fluent write-side builder with `SetHeaders()`/`AddRow()`/`SetFooter()`/`Build()→*Table`.
- **output** — `TreeBuilder`: fluent write-side builder with `SetRoot()`/`AddChild()`/`Build()→*TreeNode`.
- **output** — `GraphBuilder.Build()→Graph`: immutable graph snapshot (frozen nodes + edges).
- **output** — `Graph`: immutable value type with `Nodes()`/`Edges()` read accessors.
- **output** — Cross-shape projections: `TableToGraph(t)→Graph`, `GraphToTree(g)→*TreeNode`, `GraphToTable(g)→*Table`.
- **graph** — CQRS pure functions: `RenderDOT(g)`/`WriteDOT(w,g)`, `RenderMermaid(g)`/`WriteMermaid(w,g)` with functional options.
- **d2** — CQRS pure functions: `Render(diagram)`/`Write(w,diagram)`, `RenderGraph(g)`/`WriteGraph(w,g)`.
- **plantuml** — CQRS pure functions: `Render(g)`/`Write(w,g)`.
- **tree** — CQRS pure functions: `RenderASCII(root)`/`WriteASCII(w,root)`.
- **markdown** — CQRS pure functions: `Render(t)`/`Write(w,t)`.
- **delimited** — CQRS pure functions: `WriteCSV(w,t)`/`RenderCSV(t)`, `WriteTSV(w,t)`/`RenderTSV(t)`.
- **serialization** — CQRS pure functions: `WriteJSON`/`RenderJSON`, `WriteYAML`/`RenderYAML`, `WriteTOML`/`RenderTOML`, `WriteJSONL`/`RenderJSONL`.
- **markup** — CQRS pure functions: `WriteXML`/`RenderXML`, `WriteHTML`/`RenderHTML`, `WriteAsciiDoc`/`RenderAsciiDoc`.
- **All modules** — Godoc `Example()` functions for every CQRS function.
- **graph/table** — Benchmark baselines (100 nodes/150 edges, 100 rows/5 cols).
- **serialization/delimited/markup** — CQRS `WriteXxx` functions stream directly via standard encoders (`json.NewEncoder`, `yaml.NewEncoder`, `toml.NewEncoder`, `csv.NewWriter`, etc.) — no intermediate `[]byte`/`string` allocation.
- **output** — `TableToGraph` accepts functional options (`WithGraphNodeLabelFunc(fn)`), replacing the variadic labelFunc anti-pattern.

### Changed — Registry Dispatch Streams via CQRS

- **output.RenderTable** — Registry dispatch for JSON, YAML, TOML, JSONL, CSV, and TSV now calls the CQRS streaming functions directly instead of going through the old renderer structs. This means `output.RenderTable(data, output.FormatJSON, opts)` and `serialization.WriteJSON(w, data)` produce **byte-for-byte identical output** (proven by `TestCQRS_StreamVsRegistry_JSON/CSV`). The registry path was previously the slower, more memory-hungry code path; it is now the same streaming path as the CQRS API.
- **Trailing newline behavior change** — JSON, YAML, and TOML output via `RenderTable` now includes a trailing `\n` (from the standard encoders). The old path (`MarshalIndent` → `Fprint`) did not add one. This is the canonical Go encoder behavior and is acceptable in a breaking-change release. If exact-output comparison matters, use the CQRS golden files (`testdata/TestGolden_CQRS_*.golden`) as the reference.
- **graph** — `WriteDOT` writes directly from `Graph` nodes/edges via the shared `renderDOTString` function, eliminating the `DOTRenderer` intermediary. `DOTRenderer.Render()` delegates to the same function — zero formatting duplication.

## [0.23.1] - 2026-07-02

### Fixed

- **pre-tag-check.sh** — Removed stale `enum` and `envdetect` from the module
  list (both were merged into root in v0.18.0) and added `daghtml` (new in
  v0.23.0). The script would fail on build/test for non-existent module
  directories.

### Changed

- **daghtml** — Extracted shared `prepareRender` helper from `Render` and
  `GraphHTML` to eliminate duplicated initialization logic.
- **tui** — Migrated layered-mode tests to use the `setupLayeredTestModel`
  helper, reducing boilerplate from 11 lines to a single function call per test.

## [0.23.0] - 2026-07-02

### Added — daghtml SDK (cross-project DAG visualization extraction)

- **`daghtml/` module** — Zero-dependency Go SDK for interactive SVG DAG
  visualization in HTML pages. Renders a self-contained Sugiyama-layered graph
  with pan/zoom/touch/click-highlight. API: `Render()`, `Write()`,
  `GraphHTML()`, `StyleSheet()`, `Script()`. Uses `html/template` with
  `template.CSS`/`template.JS` typed injection for XSS safety. Embeds CSS and
  JS via `go:embed`. Independently publishable (zero-dep, like `testhelpers/`).
- **Consumer refactors** — Both `go-workflow-auditlog` (500-line inline JS)
  and `samber-do-auditlog` (306-line inline JS) replaced their duplicated
  Sugiyama DAG algorithms with adapter calls to `daghtml`. Each consumer
  writes a `buildDAGHTML()` adapter mapping domain types to `daghtml.Node`/
  `daghtml.Edge`.

### Added — DAG visualization innovations (layered mode, themes, categories)

- **Layered display mode** (`nom/`) — `RenderModeLayered` groups activities by
  DAG depth and renders each layer as a separate horizontal section, making
  parallelism explicit. Includes priority sorting (running > pending > terminal),
  placeholder skipping, and height-pressure layer collapse. Enabled via
  `WithRenderMode(RenderModeLayered)`.
- **Theme system** (`nom/`) — `Theme` struct with `SemanticColors`, symbol
  overrides, and category tints. Five presets: `ThemeDefault`, `ThemeDracula`,
  `ThemeNord`, `ThemeMonochrome`, `ThemeHighContrast`. Enabled via
  `WithTheme(theme)`. Snapshot-time resolution means renderers don't need the
  theme passed explicitly.
- **Parallelism meter** (`nom/`) — `ParallelismStats` reports running vs
  immediately-startable activities. Rendered as a `"parallel: N/M possible"`
  summary-bar segment. Enabled via `WithShowParallelism()`.
- **Critical-path ETA** (`nom/`) — `EstimatedCriticalPathRemaining()` computes
  the longest remaining-time path through the DAG. Rendered as `"~Xm critical"`
  in the summary bar. Enabled via `InlineRenderer.SetShowCriticalPathETA(true)`.
- **Critical-path priority sort** (`nom/`) — nodes on the longest-time path
  sort before non-critical siblings at the same interest level.
- **Activity categories** (`nom/`) — `ActivityCategory` field on `Activity`,
  `ActivitySnapshot`, and lifecycle events (`ActivityRegistered`,
  `ActivityStarted`). Renders a dim `[tag]` prefix when enabled. Set via events
  or `SetActivityCategory()`. Enabled via `WithShowCategory()`.
- **Status registry** (`nom/`) — `StatusDef` registry replaces hardcoded
  `ActivityStatus` switches. `RegisterStatus()` allows custom statuses.
  `AllActivityStatuses()` returns registry entries in ascending ID order.

### Added — testing, docs, and examples round

- **Nom enum parse tests** — `ParseActivityStatus`, `ParseActivityKind`,
  `IsValid()`, `AllowedValues()`, and both `Error()` types now have 100%
  coverage (was 0%). nom coverage: 91% → 93%.
- **Color-on VT test** (`nom/`) — forces lipgloss ANSI profile and asserts SGR
  sequences are present in raw output and processed into cell foreground colors
  by the VT emulator. All prior VT tests used `SetNoColor(true)`.
- **Golden-file tests** expanded to `graph/` (4: DOT simple/styled, Mermaid
  simple/no-fence), `d2/` (3: simple, shaped, empty), `serialization/` (3:
  JSON, YAML, TOML), and `plantuml/` (2: simple, shaped).
- **Fuzz test** for `formatActivityLabel` — 1.8M execs/sec, verifies no panics
  and label containment across arbitrary unicode/emoji/newline strings.
- **Format registration integration test** — verifies all 16 formats have shapes
  registered via `init()`, proving the registry-dispatch-via-init pattern.
- **teatest VT screen-level assertion** (`tui/`) — pipes teatest diff output
  through x/vt and asserts activity labels appear on the reconstructed screen.
- **Godoc examples** for `nom/` (3), `tree/` (2), and `markdown/` (3).
- **Standalone NOM InlineRenderer demo** (`examples/nom_inline_renderer/`).

### Fixed

- **Example error handling** — `examples/nom_progress` and
  `examples/diagram_export` no longer silently ignore `OnEvent` errors with `_ =`.

### Added — charmbracelet/x testing infrastructure integration

- **VT emulator test harness** (`nom/`) — feeds InlineRenderer output to a real
  virtual terminal (`charmbracelet/x/vt`) and asserts on the screen buffer,
  testing what a terminal actually displays, not just which escape codes were
  emitted. 10 tests covering first-frame draw, cursor hide/show, cursor-up
  redraw, ghost-line cleanup, sync-output mode 2026, plain-text degradation,
  frame diffing, and Finish cursor restore.
- **teatest/v2 E2E tests** (`tui/`) — drives the REAL Bubble Tea program loop
  (Init, Update, View, Cmd dispatch) using `charmbracelet/x/exp/teatest/v2`.
  7 tests covering program startup, scroll key handling, help toggle, quit
  propagation, ctrl+c, and WindowSizeMsg dispatch. First-ever E2E coverage.
- **Golden-file snapshot expansion** — expanded from `nom/`-only to `table/`
  (4 tests: basic, footer, single-column, empty) and `tree/` (4 tests: simple,
  deep nesting, single node, mixed branching). All use `ColorModeNever` for
  deterministic output.
- **Depguard allow-lists** updated for `x/vt`, `x/exp/teatest/v2` in `.golangci.yml`.

### Fixed — wide-character line counting

- **`VisibleLineCount`** (`nom/terminal.go`) — replaced ceiling-division
  approximation with grapheme-aware `ansi.Hardwrap`. The old formula
  undercounted wide-character straddling at odd terminal widths (e.g., 4 CJK
  chars at width 3 counted as 3 lines instead of the correct 4).

### Added — DAG innovations round 2 (this session)

- **DAGSummary wiring** — `SetShowDAGSummary(true)` on InlineRenderer renders
  a `"N nodes · M edges · K layers"` structural segment in the summary bar.
  `DAGSummaryWithSnapshots` now counts phases.
- **Category color tints** — when `ShowCategory` is enabled and the theme
  defines a `CategoryColor`, the tint overrides the status color on the
  activity label (not just the `[tag]` prefix).
- **`RenderMode.String()`** — returns `"tree"` or `"layered"` for logging.
- **Future-layer hiding** (`WithHideFutureLayers()`) — collapses layers where
  all nodes are still pending into a single `"N pending"` summary line.
- **Category collapse** (`WithCollapseCategories()`) — groups sibling
  activities sharing a category into a summary line (e.g. `"3 build tasks"`).
- **Auto-theme** (`WithAutoTheme()`) — detects terminal background via
  COLORFGBG and selects ThemeDefault (dark) or ThemeHighContrast (light).
- **Category auto-inference** — children inherit their parent phase's category
  when no explicit category is set on the child event.
- **TUI `C` key** — toggles critical-path-only filter view.
- **TUI `D` key** — exports dependency DAG to a DOT file in the temp dir.
- **TUI `L` key teatest E2E** — mode toggle verified through the real
  Bubble Tea program loop.
- **Golden-file tests** for layered mode (2: normal + height-pressure collapse).
- **VT emulator tests** for layered mode (3: first frame, second frame,
  height-pressure collapse).
- **Benchmark** — layered rendering at 100/500 nodes (~35μs/~86μs).
- **Integration test** — full event flow → layered render → DAG summary →
  DOT export.
- **ADR 010** (DAG topology) and **ADR 011** (status registry).
- **`examples/nom_dag/`** — standalone demo showing layered mode, categories,
  themes, and DAG summary.
- **Godoc examples** for `WithTheme`, `WithRenderMode`, `WithShowCategory`.
- **Test cache race fix** — `TestMain` redirects the timing cache to a
  per-process temp directory, eliminating the shared `~/.cache/nom-timing.csv`
  race that affected tests not using `WithCachePath`.

## [0.22.0] - 2026-07-01

Fix: replace all pseudo-versions with real v0.21.0 across sub-modules.

### Fixed

- All 47 sibling `require` directives across 18 modules now use
  `v0.0.0-00010101000000-000000000000` + `replace => ../path` (Pattern B).
  Several `go.mod` files had drifted to real sibling versions (v0.18.0, v0.20.0)
  after `go mod tidy` runs. See ADR 009.

## [0.21.0] - 2026-07-01

NOM BuildFlow integration: progress sub-steps, retry visibility, and external
estimate APIs for real-time progress visualization.

### Added — NOM BuildFlow integration (progress, retry, estimates)

- **`ActivityProgress` sub-step visibility** — progress message rendered as a dim
  `→ message` sub-line beneath the activity label. Auto-cleared on
  `SetRunning`/`SetCompleted`/`SetFailed` (a retry starts fresh). Includes a
  direct `SetActivityProgress(id, msg)` accessor.
- **`ActivityRetrying` retry visibility** — transitions a failed activity back to
  running, increments `RetryCount` (rendered as `⟳N`), and carries an optional
  `Reason` rendered as `⟳N (timeout)`. `RetryCount`/`RetryReason` persist across
  state transitions (a completed-then-retried step keeps its `⟳N`).
- **`SetEstimatedTime(id, duration)`** — inject external estimates (e.g. from a
  SQLite timing store) per-activity, bypassing the internal CSV timing cache.
- **`EstimatedTotalRemaining()`** — subscriber-owned projected remaining time
  (sum of pending full estimates + running `max(0, estimate - elapsed)`). Now
  the single source of truth for the `~Xm left` summary segment.
- **`SetEstimatedRemainingFunc(callback)`** on `InlineRenderer` — render
  `~Xm left` in the inline summary bar; the callback can delegate to
  `EstimatedTotalRemaining()`.
- **TUI `~Xm left`** — the TUI NOM summary bar now shows the remaining estimate
  directly from the subscriber (no external wiring needed). The TUI also renders
  progress/retry through its existing `RenderVisibleEntry` delegation.
- **New symbols**: `SymbolProgress` (`→`), `SymbolRetrying` (`⟳`).
- **13 new tests**: progress/retry event handling, auto-clear semantics, external
  estimate injection, summary remaining, tree rendering, multi-subscriber
  fan-out, `Reset()` clearing state, concurrent progress+retry (race-tested),
  progress-cleared-on-retry, and running-elapsed estimate subtraction.

### Changed

- `buildNOMSummary` (tui) now takes a `remaining time.Duration` parameter.
- `ActivityRetrying` gained a `Reason string` field (non-breaking, zero-value
  backward-compatible — no reason renders as plain `⟳N`).

## [0.20.0] - 2026-07-01

NOM inline renderer API refinement: `Finish()` no longer prints a completion
line (the application owns that now), and a new `RenderCompletion()` method
provides a structured one-line summary. Plus Pattern B restoration and Go 1.26.4.

### Changed — NOM inline renderer

- **`Finish()` no longer prints the completion line.** Previously it emitted
  `"AppName completed successfully after 1m15s."` (or the error variant), which
  collided with the calling application's own post-run summary and produced
  mangled overlapping output. `Finish()` now only clears the in-place frame and
  renders the final static tree. The completion message is left to the
  application layer, which has richer context (auto-fixes, artifacts, retried
  steps, etc.). **Breaking for consumers that relied on `Finish()` for the
  summary line — use `RenderCompletion()` instead.**
- **`RenderCompletion(result CompletionResult)`** — new method that renders a
  final one-line pass/fail summary (`✓ AppName completed (42 steps, 12.3s)` or
  `✗ AppName completed (3/42 steps failed, 45.6s)`). Call after `Stop()` /
  `Finish()`. Takes a structured `CompletionResult{Success, Elapsed, TotalSteps,
FailedSteps}` instead of a raw error string.

### Fixed

- **Drop broken ⏱️ emoji (`SymbolTiming`).** The multi-codepoint emoji rendered
  inconsistently across terminals, corrupting column alignment. The constant
  was removed; use `SymbolAverage` (∅) for timing-related annotations.
- **Restore Pattern B across all modules.** Several `go.mod` files had drifted
  to real sibling versions (v0.18.0, v0.20.0) after `go mod tidy` runs. All
  `github.com/larsartmann/go-output` references — root AND sibling — are now
  back at `v0.0.0-00010101000000-000000000000` with `replace` directives, as
  mandated by ADR 009. Only `testhelpers/` retains real published versions.
- **Fix broken `examples/tui_progress`** — referenced the removed `SymbolTiming`.
- **Fix integration test for new `Finish()` behavior** — the failure-display
  test was still asserting the old completion-line output.
- **Fix pre-existing lint issues in `nom/tree_render.go`** — `cyclop` on
  `walkSubtree` (DFS traversal, inherently branchy) and `exhaustive` on
  `computePhaseCounts` switch (default handles non-terminal statuses).

### Removed

- `nom.SymbolTiming` — broken emoji constant, replaced by `SymbolAverage`

### Changed — infrastructure

- **Go 1.26.4** across all modules
- **`.buildflow-resume.json` untracked and gitignored** — transient CI artifact
  that was accidentally committed
- nixpkgs and `charmbracelet/x/exp/golden` dependency updates

## [0.18.0] - 2026-06-22

Major architecture change: migrated from stale-real-pins + replace (the version-rot
trap) to Pattern B (committed `v0.0.0-00010101000000-000000000000` + replace). See
[ADR 009](docs/adr/009-pattern-b-versioning.md).

### Changed — Pattern B versioning

- **All inter-module sibling deps now use `v0.0.0-00010101000000-000000000000` + replace.**
  This eliminates ALL sibling version-pin maintenance. Only root and `testhelpers/`
  retain real published versions. Sub-modules are build-boundary optimizations, not
  independently `go get`-able packages.
- **`enum/` and `envdetect/` merged into root.** Their functions (`ParseEnum`,
  `ContainsEnum`, `EnumAllowedValues`, `IsCI`, `IsNoColor`, `CIEnvVars`) are now in
  `package output` (files: `enum.go`, `envdetect.go`). The sub-module directories
  were deleted.
- **`userjourney_test.go` and `render_tabledata_test.go` moved to `integration/`.**
  These cross-module tests previously activated sub-module format registrations
  via blank imports in root's test binary. Under Pattern B, root's `go.mod` must
  stay clean — cross-module tests belong in `integration/`.
- **Module count reduced from 20 to 18** (enum + envdetect merged into root).
- **`flake.nix`, `go.work.example`, `RELEASE.md`** updated for 18-module workspace.

### Removed

- `github.com/larsartmann/go-output/enum` — merged into root `package output`
- `github.com/larsartmann/go-output/envdetect` — merged into root `package output`
- Mono-version lockstep tagging policy (all modules at same vX.Y.Z) — replaced by
  Pattern B (only root + testhelpers tagged)

## [0.17.2] - 2026-06-22

Patch release. Fixes a nil-pointer panic in the bubbletea TUI render path
triggered under terminal height pressure, and eliminates a type-duplication
split-brain introduced during the initial fix.

### Fixed — TUI nil-pointer panic

- **Eliminate TUI panic under height pressure.** When completed children were
  elided under terminal height pressure (`elideCompletedUnderPressure`), the
  tree appended a synthetic collapse-marker entry with `Node == nil`.
  The inline renderer (`renderLine`) checked `CollapsedCompleted > 0` first and
  never touched `Node` — but the bubbletea TUI path called
  `VisibleNodesWithSnapshots`, which copied the nil into a `[]*ActivityNode`,
  then `RenderNode` dereferenced `node.ID` → panic. Fix: new marker-aware
  `VisibleEntry` / `VisibleEntriesWithSnapshots` / `RenderVisibleEntry` API;
  the TUI render and mouse-click paths now use it, so collapse markers are
  rendered explicitly (`⋯ N completed`) and never dereferenced as nodes.

### Changed — type model cleanup

- **Eliminate `visibleEntry`/`VisibleEntry` split-brain.** The initial fix
  created an exported `VisibleEntry` that duplicated the unexported
  `visibleEntry` field-by-field with mapping boilerplate in both directions.
  Promoted `visibleEntry` to the single exported `VisibleEntry` — deleted the
  unexported type, updated all internal references, and simplified
  `VisibleEntriesWithSnapshots` + `RenderVisibleEntry` to one-liner delegates.
- **Remove dead `RenderNode` parameter.** The second parameter `_ []*ActivityNode`
  was vestigial (never read). Removed from the signature; updated all call sites.

### Docs

- **Documentation accuracy sweep.** Corrected stale references across all
  project docs to match the v0.17.x codebase state: AGENTS.md phase-detection
  pattern updated (ID-prefix → `ActivityKind`); added sealed-Event, frame-diffing,
  and writer-aware-TTY patterns; fixed ADR count (7 → 8). FEATURES.md removed
  phantom `internal/gentest` row, marked deleted event accessor interfaces as
  REMOVED, added `ActivityKind` + sealed-Event rows, updated InlineRenderer
  capabilities, fixed ActivityStatus shape-mapping claim. README.md removed
  misleading `internal/` stability claim. TODO_LIST.md date bumped.

## [0.17.1] - 2026-06-22

Patch release. Two motivations: (1) ship a real user-facing fix for the NOM
inline-renderer repetition bug, and (2) close out v0.17.0 with the lockstep
dependency realignment that should have shipped inside v0.17.0 itself. The
latter makes the v0.17.x dependency graph self-consistent — consumers pulling
`nom@v0.17.0` previously got a build graph where sibling modules pinned older
roots. No public API changes; drop-in upgrade from v0.17.0.

### Fixed — NOM inline renderer

- **Eliminate the inline-renderer repetition bug.** The renderer repainted the
  full tree every 200ms tick even when nothing changed; over terminals that
  lack synchronized-output support (mode 2026), cursor-up/clear-line codes
  fail to overwrite, causing each tick to append a full copy of the frame.
  Five coordinated fixes:
  - **Frame diffing** — `Draw()` compares the new frame against `lastFrame`
    and emits zero bytes when identical (mirrors bubbletea v2's
    `cursedRenderer.viewEquals()` early-exit).
  - **Writer-aware TTY detection** — `detectNoColor()` / `detectPlainText()`
    now probe the writer's own FD via `x/term.IsTerminal`, not the hardcoded
    `os.Stdout`. Fixes the stdout/stderr mismatch where BuildFlow renders to
    stderr but TTY was detected on stdout.
  - **Sync-output gating** — `\033[?2026h` / `\033[?2026l` codes are emitted
    only when `writerIsTTY` is confirmed; non-TTY writers (pipes, buffers)
    get cursor-up/clear-line but no sync wrapping.
  - **Panic recovery** — `refreshLoop` carries a deferred `recover` that
    restores the cursor on crash.
  - **SIGWINCH handling** — a `listenForResize` goroutine invalidates the
    frame cache on terminal resize, forcing a full redraw.
    All hand-rolled `\033[...]` magic strings replaced with canonical constants
    from `github.com/charmbracelet/x/ansi`. Six new behavioral tests added
    (frame diffing, sync-code gating, SIGWINCH invalidation, panic recovery,
    concurrent safety); golden files regenerated.
- **`writerIsTTY` is now authoritative.** `SetPlainText(false)` on a non-TTY
  writer previously created an impossible state: cursor-up/clear-line codes
  emitted to a pipe. `snapshotConfig()` now computes
  `effectivePlainText = plainText || !writerIsTTY`. A non-TTY writer always
  degrades to plain text; the only valid direction is TTY→plain, never
  pipe→inline. Test helpers set `writerIsTTY=true` directly to simulate a
  terminal for tests that exercise the inline cursor-code path.
- **Lint cleanup.** Replaced deprecated `ansi.SetSynchronizedOutputMode` /
  `ansi.ResetSynchronizedOutputMode` / `ansi.CursorUp1` with current
  equivalents (`SetModeSynchronizedOutput` / `ResetModeSynchronizedOutput` /
  `CUU1`); reworded a comment to avoid a godox trigger; added `os/signal`
  and `syscall` to the depguard allow list for the SIGWINCH handler.
- **Data race on `lastFrame` resolved.** `SetPlainText()` wrote `r.lastFrame`
  under `tickMu` while `Draw()` read/wrote the same field under `renderMu` —
  two different mutexes with no mutual exclusion, detected by the race
  detector. `lastFrame` is now guarded exclusively by `renderMu`; the
  "force redraw on mode change" signal flows through the config snapshot
  (`lastFramePlain` tracks the mode alongside the frame string). This
  respects the documented two-mutex design by never crossing the boundary.

### Changed

- **Lockstep dependency realignment (v0.17.0 follow-up).** All 19 sub-module
  `go.mod` files now reference root `v0.17.0` (and `tui` references
  `nom/v0.17.0`), instead of a mix of stale v0.13.0 / v0.16.0 pins. This is
  the alignment that should have shipped inside v0.17.0; cutting v0.17.1
  makes the v0.17.x graph self-consistent for consumers who pull tagged
  versions rather than source.

### Docs

- Comprehensive README rewrite end-to-end: new headline + tagline; fix broken
  legacy imports throughout (`output.NewMarkdownTable()` →
  `markdown.NewMarkdownTable()`, etc.); promote NOM/TUI to a top-level
  section with event-driven subscription pattern and `DisplayMode` flags; add
  format gallery with real rendered output; reorganize format table by
  module; add `pkg.go.dev` badge, Go 1.26+ requirement, contributing/architecture
  pointers; fix the `cancelFunc` / `tableData` / `ActivityCompleted.Name`
  examples that would not compile or would silently corrupt the timing cache.

## [0.17.0] - 2026-06-20

Breaking type-model release. Three refactors harden the NOM event and activity
types into typed, sealed, decoupled domain forms, removing string-based
dispatch, leaky framework coupling, and lying name conventions. ADR 006 marks
NOM APIs experimental pre-v1.0, so these breaking changes are permitted. The
render hot-path O(n) elimination ships as non-breaking performance work in the
same release.

### Changed — Breaking (NOM type-model hardening)

- **`Event` is now a sealed sum type.** The `Event` interface carries an unexported `isEvent()` marker; concrete structs (`WorkflowStarted`, `ActivityCompleted`, …) replace the open interface + `GetEventType()` string dispatch. All five optional accessor interfaces (`WorkflowEventAccessor`, `DependenciesAccessor`, `HostAccessor`, `DownloadAccessor`, `KindAccessor`) are deleted — handlers read event fields directly via an exhaustive Go type switch. This makes silent event-routing typos a compile error instead of a runtime drop. Callers that implemented local accessor structs (tests, examples, integration) drop the boilerplate (~420 net lines) and construct concrete event types directly.
- **`ActivityKind` replaces the `"phase:"` ID-prefix convention.** Phase detection was `strings.HasPrefix(id, "phase:")` — a lying name that claimed to signal kind but was an opaque string matched at render time. `ActivityKind` (`ActivityKindTask` / `ActivityKindPhase`) is set at construction via `NewPhase()` and threaded through `ActivitySnapshot` (`snap.IsPhase()`). `isPhaseID` and the dead `ActivityNode.IsPhase()` (zero callers) are deleted. Callers that prefixed IDs with `"phase:"` to obtain phase rendering now call `NewPhase(id, name)` instead.
- **`Activity` no longer embeds `output.GraphNode`.** The domain type leaked diagram-export concerns (`Shape`, `Style`, `Metadata`) into the domain model and required `applyVisualStyle()` to mutate graph fields on every lifecycle transition. `Activity` now holds only identity + lifecycle + NOM display state (`ID`/`Label` are direct branded-type fields); `Shape` and `GraphStyle` are projected from `Status` at `subscriberView.Nodes()`, so the framework coupling lives at the export boundary. `applyVisualStyle()` becomes the slim `applyDisplayStyle()` (terminal `Symbol`/`Color` only).
- **`Activity.CurrentElapsed` field removed** (see Performance below). Callers reading elapsed off `*Activity` now read `ActivitySnapshot.CurrentElapsed`.

### Changed — Performance (render hot-path O(n) elimination)

- **`GetActivityCounts()` is now O(1)** instead of O(n) per render frame. The subscriber maintains an incrementally-updated `ActivityCounts` cache (`applyCountsDelta` on every state transition). Previously, the summary bar scanned all activities every tick (~10×/sec); now it reads a pre-computed value. At 10,000 activities this is ~1000× faster (flat ~10ns regardless of count, verified by benchmark). This ports the core algorithmic advantage of upstream nix-output-monitor's `DependencySummary` monoid. The invariant is verified by `TestActivityCountsCache_LifecycleConsistency` (brute-force recount vs cache after every event).
- **`UpdateRunningActivityElapsed()` deleted.** `CurrentElapsed` is now derived at snapshot time from `StartTime`/`EndTime`/`Status` inside `SnapshotActivities()` (`activity.elapsedAt(now)`), eliminating the per-tick O(n) write scan that ran every 100ms. Renderers read `ActivitySnapshot.CurrentElapsed` unchanged — the snapshot is the single source of truth for display timing. Callers that invoked `UpdateRunningActivityElapsed()` (inline renderer, TUI, examples, integration tests) simply drop the call; snapshots are always current by derivation.

### Changed — Other

- **Lockstep dependency bump.** All 17 sub-module `go.mod` files now reference root `v0.16.0` (tui also `nom/v0.16.0`), reflecting the mono-version tagging policy. Sub-modules build against root unchanged since the v0.17.0 breaking changes are nom-internal.

### Fixed

- **Restored `CODE_OF_CONDUCT.md`.** The file was auto-deleted by the BuildFlow pre-commit hook during the v0.16.0 lockstep dep bump (the same recurring issue documented in AGENTS.md "Gotchas" that struck the v0.14.0 release). Restored from the last known-good revision.

## [0.16.0] - 2026-06-20

Feature release: NOM-style rendering capabilities ported from the original
nix-output-monitor, plus a consolidation of the inline renderer's locking
model and CI/environment hardening. All new features are **backward-compatible**
— host/download/node-class are dormant opt-in annotations that render only
when populated.

### Added — NOM Feature Ports

- **`NodeClass` (root/twig/leaf)** — `ActivityNode.Class()` mirrors NOM's `mapRootsTwigsAndLeaves`. Root nodes now render **bold** so top-level activities stand out from intermediaries and leaves. (Golden files regenerated for the intentional root-styling change.)
- **Host column** — `ActivitySnapshot.Host` + optional `HostAccessor` event interface. Rendered as a dim `@host` tag when an event populates it; dormant otherwise. Mirrors NOM's host column.
- **Per-activity download progress bars** — `ActivitySnapshot.Download` (`DownloadProgress{Downloaded, Total int64}`) + optional `DownloadAccessor`. Rendered as a compact `▕████░░░░▏ 45%` bar while an activity is running; dormant otherwise. `formatBytes` renders human-readable sizes.
- **Height-pressure collapse marker** — when completed children are elided under `maxHeight` pressure, the renderer emits a faint `⋯ N completed` line so the collapsed work is visible rather than silently gone.
- **`SetMaxHeight`** — updates the tree-height cap at runtime, race-free (read via the lock-protected `snapshotConfig`).
- **`SetPlainText`** — runtime override for plain, append-only output (no cursor/sync escape codes). `plainText` is now part of `rendererConfig`, consistent with all other config.

### Added — Tests & Tooling

- **`scripts/pre-tag-check.sh`** (from v0.15.0, now exercised) — builds and tests every module with `-race` on the concurrency-sensitive ones before a tag is cut.
- **`nom_progress` example smoke test** — guards against the blank-render regression class.
- **Inline-renderer failure integration test** — verifies a failed activity + propagated workflow error surface through `Draw` and `Finish`.
- **Render-lock contention benchmarks** — `RenderUnderStepChurn`, `SnapshotActivities_Parallel`, `InlineRenderer_Draw`, `DrawWithChurn`.
- **`NodeClass`, host/download, collapse-marker, `DownloadProgress.Fraction` unit tests.**

### Changed — Consolidations

- **Single config snapshot** — `Draw`, `Finish`, and `renderSummary` each did scattered `tickMu.RLock` field reads (and `renderSummary` re-acquired the lock `Draw` already held). Replaced with one `snapshotConfig()` returning an immutable `rendererConfig`. `maxHeight` is now part of the snapshot. `renderMu` stays separate — merging would reintroduce the documented `Stop()` deadlock.
- **Inline renderer CI degradation** — `detectPlainText()` (evaluated at construction) returns true under `envdetect.IsCI()`; `Draw` then appends frames line-by-line instead of cursor-up/clear-line/sync codes that corrupt captured CI logs.

### Fixed

- **Cyclop lint violations** in `Draw` and `walkSubtree` (both exceeded 13 after feature additions) — extracted `buildRedrawOutput` and `appendCollapseMarker` as focused helpers.

## [0.15.0] - 2026-06-20

Design-smell cleanup following the v0.14.0 type-model refactor. Two breaking
API changes remove footguns that the snapshot refactor exposed: a `*Activity`
parameter that was silently discarded, and convenience renderers that produced
blank output when invoked without snapshots.

### Changed — Breaking

- **Deleted nil-snapshot footgun wrappers**: `RenderString`, `RenderWithWidth`, `VisibleNodes` — they silently passed nil snapshots, producing blank labels. Callers now use `RenderWithSnapshots(snapshots, maxHeight, maxWidth)` / `VisibleNodesWithSnapshots(snapshots, maxHeight)`. The "render with no data" mistake is now unrepresentable.
- **`AddActivity` signature simplified**: removed the dead `*Activity` parameter (it was silently discarded after the snapshot refactor — a "lying" signature). New: `AddActivity(id ActivityID, deps []ActivityID)`.

### Added

- **`scripts/pre-tag-check.sh`** — pre-release verification that builds and tests every module (with `-race` for the concurrency-sensitive `nom`/`tui`/`integration` modules) before a tag is cut. Accepts an optional `vX.Y.Z` argument to also verify the tree is clean and the tag does not already exist.

### Fixed

- **Compile-broken integration test, TUI test, and example** after v0.14.0 refactor — rewritten to use `SnapshotActivities` + `RenderWithSnapshots`.
- Removed an accidentally committed binary (`examples/nom_progress/nom_progress`) from the repository.

## [0.14.1] - 2026-06-20 _(tui module only)_

### Fixed

- **`tui.Subscriber()` re-exported** — the v0.14.0 hardening unexported it, but BuildFlow (the primary external consumer) needs it to dispatch lifecycle events. Re-exported as public API. No other module changed; only `tui/v0.14.1` was tagged.

## [0.14.0] - 2026-06-20

Pre-v1 cleanup, rendering bug fixes, data-race elimination, and dead-code removal.

### Added — API Stability

- **`nom.ActivitySnapshot`** — immutable value copy of mutable activity fields, taken under the subscriber's read lock via `SnapshotActivities()`. The dependency tree renderer consumes snapshots instead of reading a shared pointer, eliminating the data race at the type level.
- **`nom.DependencyTree.RenderWithSnapshots(snapshots, maxHeight, maxWidth)`** / **`VisibleNodesWithSnapshots(snapshots, maxHeight)`** — the explicit snapshot-consuming render API.
- **`nom.ActivityCounts.Summary()`** / **`.CompletionPercent()`** — single source of truth for count formatting, shared by the inline renderer and the TUI (eliminates the prior split-brain).

### Changed — Breaking

- **Eliminated the shared `*Activity` pointer from `ActivityNode`.** This was the root cause of every NOM renderer data race — event handlers mutated the same `*Activity` the renderer read, with no synchronization. `ActivityNode` now holds only an `ActivityID` and tree structure. All mutable fields are consumed via `ActivitySnapshot`. The lock-based bandaid (`RenderTree`, `WithSubscriberRLock`) is deleted.
- **Removed the `ActivityStatusPaused` status.** It was fully decorated (symbol, color, shape, sort priority) but had no `EventActivityPaused` constant, no subscriber handler, and `SetPaused()` had zero callers — unreachable through the event system. `ActivityStatusPending` previously _reused_ Paused's symbol/color, making the two indistinguishable; Pending now has its own honest identity.
- **`SymbolPaused` → `SymbolPending`** (glyph `⏸` → `○`), **`SemanticColors.Paused` → `SemanticColors.Pending`**, and the deprecated `ColorPaused` alias is removed.
- **`ActivityStatus.Interest()`** renumbered after Paused removal: `failed=0, running=1, pending=2, completed=3`.
- **Removed deprecated functions:** `nom.EnsureBuild`, `nom.ParseActivityID`/`ParseWorkflowID`, `graph.NewGraphNodeID`/`NewGraphNodeLabel`, `delimited.MarshalTSV(any)` (+ `writeTSVData`, `ErrUnsupportedType`).
- **Removed deprecated color aliases:** `ColorRunning`/`ColorCompleted`/`ColorFailed`/`ColorInfo`/`ColorPhase` — use the `Colors.X` fields.
- **Removed speculative `OperationSymbol` + `OperationTypeDownload`/`OperationTypeUpload`** — a stringly-typed mapping with no production caller. `SymbolDownload`/`SymbolUpload` remain as palette members.
- **`tui/` public surface minimized.** Unexported internals not part of the public contract: Bubble Tea message types, `UpdateType`, `WorkflowState`, `ProgressStep`, `TickCmd`, `MsgNoActivitiesToDisplay`. (`Subscriber()` was later re-exported — see [Unreleased].) Removed dead `CancelMsg` and `SeparatorLineEquals`.

### Fixed

- **Data race in `InlineRenderer.renderSummary`** on `startTime` (TOCTOU) — snapshotted once under `tickMu.RLock()`.
- **Deep-nested trees overflowed `maxWidth`** — the final styled line is now truncated to the terminal width.
- **`FormatDuration` showed `90m` for ≥1h durations** — added hours branch (`1h`, `1h30m`, `24h`).
- **Four inline-renderer races/deadlocks** closed (config setters, background refresh, Finish).
- **`TimingCache.EnsureLoaded` blocked all concurrent `GetMedian` reads during file I/O** — now reads the file lock-free, then re-acquires the write lock to publish (mirrors `saveAsync`).

### Removed — Dead Code

- `nom.FormatTimingInfo` (buggier duplicate of `FormatActivityNodeTiming`), `nom.GetActivitySummaryString` (params named `uploading`/`downloading` but fed `completed`/`failed`), `nom.Activity.Elapsed()` (0 callers; would race), `nom.SummaryWithTotal()` (extracted but never wired).
- `nom.DependencyTree` dead fields `buildOnce sync.Once` and `order []ActivityID`.

### Tests

- End-to-end integration test: full workflow → events → inline render → Finish.
- `FormatDuration` fuzz test (full int64 ns range, 3M+ execs clean).
- `formatActivityLabel` benchmark across all activity statuses.
- Coverage for `Copy()` nil-metadata, `removeChild`, `StripANSI`, `MultiSubscriber.Subscribers()`, and CJK/emoji `VisibleWidth`/`VisibleLineCount`.

## [0.13.0] - 2026-06-18

### Added — New Modules

- **`markdown/` module** — Markdown table renderer extracted from root into an independent sub-module. Self-registers via `init()` for `output.RenderTableData()` dispatch. Root no longer carries Markdown rendering code; importing `markdown/` activates `FormatMarkdown`.
- **`tree/` module** — ASCII tree renderer (`ASCIITreeRenderer`) extracted from root into an independent sub-module. Self-registers via `init()` for `FormatTree` dispatch. Box-drawing characters, depth-based color cycling, metadata summaries.

### Added — nom/ Composition Refactor (ADR 007)

- **`nom.Activity`** — unified activity type embedding `output.GraphNode` (ID, Label, Shape, Style, Metadata) + temporal domain fields (Status, StartTime, EndTime, EstimatedTime, Err, Dependencies). Single source of truth for identity, visual representation, and state.
- **`nom.ActivityStatus.NodeShape()` / `.GraphStyle()`** — mappers from domain status to root's visual types. Same status now drives both terminal lipgloss styling AND diagram export (DOT/Mermaid/D2/PlantUML).
- **`nom.ActivityStore`** — map-backed store with `Nodes() []output.GraphNode` / `Edges() []output.GraphEdge` projections. Any `output.GraphRenderer` can consume live progress state for diagram export.
- **`nom.MultiSubscriber`** — `io.MultiWriter`-style fanout for `EventSubscriber`. Dispatches events to N subscribers; nil subscribers skipped; errors from one don't block others.
- **`nom.NOMSubscriber.Store()`** — exposes the `ActivityStore` for diagram export.
- **`nom.Symbol` typed constants** — `SymbolRunning`, `SymbolCompleted`, `SymbolFailed`, `SymbolPaused`, `SymbolDownload`, `SymbolUpload`, `SymbolTiming`, `SymbolAverage`, `SymbolTotal`, `SymbolPhase`. Replaces bare `string` symbols with a typed `Symbol` type, preventing accidental mixing with arbitrary strings.
- **`nom.AllActivityStatuses`** — complete iterable list of valid `ActivityStatus` values, backing `ParseActivityStatus()`, `IsValid()`, and `AllowedValues()`.

### Added — New Types

- `LineStyle` enum (`LineStyleSolid`, `LineStyleDashed`, `LineStyleDotted`) with `IsValid()`/`String()` — replaces free-form string on `EdgeStyle.Style`
- `Direction` enum (`DirectionDown`/`Up`/`Left`/`Right`) with `ToD2Direction()`/`ToRankDir()` — bridges D2 and DOT layout vocabulary
- `ActivityCounts` struct with `Running`/`Completed`/`Failed`/`Pending` fields and `Total()` method — replaces 4 unnamed int returns from `GetActivityCounts()`

### Added — Documentation

- **ADR 008** — Dedup workflow decision: 5-step checklist for evaluating `art-dupl` clone groups at threshold `t=24`.
- **`RELEASE.md`** — Release process documentation for the 20-module mono-version workspace.
- **`ROADMAP.md`** — Long-term direction and raw ideas.
- Cross-reference comments on `nom.StatusStringUnknown` / `tui.WorkflowStateStringUnknown` documenting both use `"unknown"` for the same purpose.

### Changed — Breaking (0.x — pre-1.0 API cleanup)

- **`nom.ActivityNode`** now embeds `nom.Activity` (which embeds `output.GraphNode`) instead of `DisplayState`. Removed fields: `ActivityNode.ActivityID`, `ActivityNode.ActivityName`. Use `node.ID.Get()` and `node.Label.Get()` from the embedded `GraphNode` instead.
- `GraphShape` → `NodeShape` (type), `ShapeBox` → `NodeShapeBox`, `ShapeEllipse` → `NodeShapeEllipse`, etc. — disambiguated from data-capability `Shape` enum (`ShapeTable`, `ShapeTree`, `ShapeGraph`)
- `GraphStyle.FillColor` → `Fill`, `GraphStyle.StrokeColor` → `Stroke` — aligned with `D2NodeStyle` field names
- `EdgeStyle.Style` field → `EdgeStyle.Line` (type changed from `string` to `LineStyle`)
- `TableDataMarshaler` → `TableDataRenderer`, `AnyDataMarshaler` → `AnyDataRenderer` — unified terminology
- `RegisterTableDataMarshaler` → `RegisterTableDataRenderer`, `RegisterAnyDataMarshaler` → `RegisterAnyDataRenderer`
- `nom.InlineRenderer.Render()` → `nom.InlineRenderer.Draw()` — resolves split-brain M4: `Render()` is now reserved for the `output.Renderer` contract `(string, error)` project-wide. `Draw()` writes a frame to the configured `io.Writer` (void return).
- `nom.DependencyTree.Render(maxHeight)` → `nom.DependencyTree.RenderString(maxHeight)` — same finding: the bare-string return (errors encoded into the string) is now distinguished from the canonical `(string, error)` contract.
- `nom.TreeNode` renamed to `nom.ActivityNode` — eliminates exported name collision with `output.TreeNode` (the generic diagram tree node). Mechanical rename across 12 nom/ files + tui/ references.
- `tui.TimingFormat` renamed to `tui.timingFormatWithIcon` (unexported) — eliminates name collision with `nom.TimingFormat`. The TUI version bakes in the `⏱️` emoji; the NOM version keeps symbol separate from format string.
- `nom.GetWorkflowID()` returns `WorkflowID` instead of `string` — matches the `WorkflowEventAccessor` interface return type.

### Changed — Non-Breaking

- `ColorModeAuto.ShouldColor()` detection functions are now overridable variables (`stdoutIsTerminal`, `noColorEnv`, `ciEnv`) for deterministic testing
- `BubbleTeaProgressReporter` no longer mutates model fields directly from caller goroutine — all mutations flow through `send()` → `model.Update()`, eliminating the data race (#22)
- **Color detection centralized** — root `isNoColor()` now checks `TERM=dumb`; nom `detectNoColor()` now checks all 5 CI env vars (`CI`, `GITHUB_ACTIONS`, `GITLAB_CI`, `JENKINS_URL`, `BUILDKITE`). Both delegate to the shared **`envdetect`** module (`envdetect.IsCI()` / `envdetect.IsNoColor()`).
- **`nom.Colors` struct** centralizes the semantic color palette. Deprecated aliases (`ColorRunning`, `ColorCompleted`, etc.) point to `Colors.X` fields for backward compatibility.
- **`delimited.tableDataWriter` interface now includes `WriteFooter`** — footer rows written via dedicated method instead of `WriteRow`, matching the streaming API.
- **`ActivityStatus` documented as intentionally separate from `tui.WorkflowState`** (split-brain m3) — they share `Running`/`Completed` values but model different lifecycles (single activity vs whole workflow).
- **Canonical branded-ID paths documented** (split-brain m6) — `D2NodeID`/`D2NodeLabel` brand types live in root so both root and `d2/` callers see the type alias without a circular import.

### Removed

- `RenderOptions.GraphID` — dead code, no marshaler ever read it. Use `DOTRenderer.SetGraphID()` directly.
- **`nom.ColorWarning`** — was identical to `ColorRunning` (`lipgloss.Color("11")`) with zero callers.
- **`tui.ProgressModel.timingCache` field** — stored a `*nom.TimingCache` that was never read.
- **`nom.ActivityStore` ghost system** (155 LOC) — dead code that was never wired into the subscriber lifecycle. Replaced by the real `ActivityStore` projection.
- **`nom.Activity.Dependencies` and `OperationType` fields** — dead fields with zero readers.

### Fixed

- **Test interface redeclarations eliminated** — `serialization/testhelpers_test.go` now uses `output.GraphRenderer` directly instead of a re-declared `graphRenderer`. `integration/renderer_test.go` now uses `output.Renderer` directly instead of a re-declared `renderer`.
- **All bare event-string literals replaced with `nom.Event*` constants** — 34 literals across `nom/subscriber_test.go`, `tui/`, `integration/`, `examples/` now use `nom.EventWorkflowStarted`, `nom.EventActivityCompleted`, etc.
- **Hardcoded `"No activities to display"` literal** in `tui/view.go` replaced with `MsgNoActivitiesToDisplay` constant.
- **`nom.detectNoColor()` now checks terminal** — aligned with root's `isStdoutTerminal()` gate. Previously nom would emit ANSI color codes even when piped to a file.
- **20/20 split-brain findings resolved** — see `docs/status/` reports for comprehensive elimination details.
- **Hermetic test isolation** — nom/output tests no longer leak global state between test runs.

### Internal

- **CI duplication gate** — `art-dupl -t 24` integrated into CI loops across markdown/ and tree/ modules.
- **Module count: 18 → 20** — markdown/ and tree/ extracted as independent sub-modules.

## [0.12.0] - 2026-06-17

### Added

- **`MermaidRenderer.SetCodeFence(bool)`** — raw flowchart syntax for `.mmd` files, Mermaid CLI, and embedded diagrams.
- **Per-node `GraphStyle` in Mermaid and PlantUML** — `fill`, `stroke`, `font-color`, and `font-size` are now honored. Replaces the hardcoded pink Mermaid classDef and rigid PlantUML skinparam defaults.
- **`GraphBuilder.DedupEdges()`** — removes duplicate edges by `(from, to)` in-place.
- **DOT typed layout enums** — `RankDir` and `SplineStyle` make invalid layout values unrepresentable, with `Parse`/`String`/`IsValid`/`AllowedValues`.
- **`DOTRenderer.SetRankDir(RankDir)`**, **`SetSplines(SplineStyle)`**, **`SetNodeSep`**, **`SetRankSep`** — configurable DOT layout attributes (defaults preserved).

### Changed

- **Root `go.mod` no longer requires `serialization`** — importing `graph`, `plantuml`, or `d2` no longer transitively pulls `go-faster/yaml`, `go-toml/v2`, `go-faster/jx`, or `segmentio/asm` into consumers.
- **Diagram renderer API stability documented** — ADR 006 now defines stable/experimental tiers for `GraphRenderer`, Mermaid, DOT, PlantUML, D2, and NOM/TUI APIs.

### Fixed

- **`escape.SlugifyID`** now handles dots, asterisks, brackets, braces, and parentheses, preventing silent node ID collisions like `foo.bar` ↔ `foo_bar`.

## [0.11.0] - 2026-06-17

### Added

- **`nix run .#test-race`** — new nix app running `go test -race -count=1` for the `nom/` and `tui/` concurrency-sensitive modules.
- **`ActivityStatus.Interest()`** — priority ordering is now a method on the enum type, replacing the standalone `activityInterest()` function.
- **Completed-subtree collapsing** — under height pressure, completed children are elided to prioritize active work (running, failed, pending).
- **Completion percentage in summary bar** — shows `(N%)` where N = (completed + failed) / total.
- **iTerm2 synchronized updates** — inline renderer frames wrapped in `\x1b[?2026h/l` for flicker-free redraws.
- **E2E smoke test** for inline renderer lifecycle (Start → events → Refresh → Stop → Finish).
- **Benchmarks** for `RenderWithWidth` and `childPriority` hot paths.
- **Dedicated tests** for `elideCompletedUnderPressure` and `ActivityStatus.Interest()`.

### Changed

- **TOML renderer wraps rows in `[[row]]`** — TOML cannot encode a bare `[]map[string]string` as document root; rows are now nested under a named key producing valid array-of-tables syntax.
- **ANSI parsing delegated to `charmbracelet/x/ansi`** — `StripANSI`, `VisibleWidth`, `TruncateVisible` now delegate to `ansi.Strip`, `ansi.StringWidth`, `ansi.Truncate`, removing 128 lines of hand-rolled scanner code. Direct `runewidth` dependency eliminated.
- **`Finish()` now calls `Stop()` first** — prevents concurrent tree access between the background render goroutine and the final render.
- **`RenderNode` signature documented** — the second parameter is now named `visibleNodes` (was `_ []*TreeNode`), honestly documenting it as reserved for future width-aware truncation.
- **`log.Printf` → `slog.Error`** in TUI lifecycle per how-to-golang policy.
- **Test refresh rendezvous** — replaced `time.Sleep(50ms)` with deterministic `renderNotify` channel in `TestInlineRenderer_Refresh_TriggersRender`.

### Fixed

- **TOML round-trip test failure** — `nix run .#test` was red on integration/serialization due to `toml: cannot encode a []map[string]string as a document root`.
- **TUI data races** — `go test -race` in tui/ failed on 18 tests; reporter tests now use `newTestReporter()` helper that prevents the real Bubble Tea program from starting.
- **Registry test pollution** — `TestRegisterTableDataMarshaler_ConcurrentAccess` leaked "race-test-\*" formats into the global registry; `TestRegisteredTableDataFormats` now checks known-good formats instead of asserting all are valid.
- **Dead code in `elideCompletedUnderPressure`** — removed unreachable guard `visibleCount+maxHeight <= 0`.

## [0.9.0] - 2026-06-12

### Added

- **`RenderAnyData`** — new registry-based dispatch for rendering arbitrary `any` data (not just `TableData`). JSON, YAML, and TOML register `AnyDataMarshaler` handlers via `init()`.
- **`RegisterAnyDataMarshaler`** / **`RegisteredAnyDataFormats`** — register and introspect any-data marshalers.
- **`RegisteredTableDataFormats`** — returns all formats with registered `TableDataMarshaler` entries.
- **`TableData.AddRowChecked(row []string) error`** — fail-fast row addition that returns `ErrColumnMismatch` when column count differs from headers.
- **`nom.Event*` constants** — typed event string constants (`EventWorkflowStarted`, `EventActivityCompleted`, etc.) replacing bare string literals for safer event dispatch.
- **All 16 formats register as `TableDataMarshaler`** — D2, DOT, Mermaid, and PlantUML now register via `init()`, making `RenderTableData()` dispatch all 16 formats when sub-modules are imported (previously only 10 were registered).
- `testhelpers.AssertLineCount`, `AssertLastLineContains`, `AssertErrorContains` — new shared test assertions.
- `tui/colors.go` — extracted all color and layout constants from scattered inline values.
- `escape/fuzz_test.go` — fuzz tests for all escape functions.

### Changed

- **Generic `formatRegistry[T]`** replaces 3 separate mutex+map registry patterns (shape capabilities, table-data marshalers, any-data marshalers). Eliminates duplicate mutex boilerplate.
- `RenderTableData()` doc updated: all 16 formats are now dispatchable with sub-modules imported.
- NOM subscriber handlers simplified — reduced complexity in event routing.
- NOM `DisplayState` embedded directly, removing indirection.
- TUI reporter and view rendering refactored for clarity.
- D2, graph, plantuml `dt.Build()` errors now propagated instead of silently discarded.
- NOM timing cache async save errors now logged instead of swallowed.

### Deprecated

- `delimited.MarshalTSV(data any)` — use `MarshalTSVFromTableData` or `TSVWriter` directly.
- `graph.NewGraphNodeID` / `graph.NewGraphNodeLabel` — use `output.NewBrandedID` directly.
- `nom.ParseActivityID` / `nom.ParseWorkflowID` — use direct type conversion with manual validation.

### Internal

- Coverage improvements across 5 modules (nom tree/render/subscriber, table registry, serialization, testhelpers).
- Test deduplication across 22 files — shared helpers extracted to `testhelpers/`, table-driven patterns.
- Registry benchmarks for generic `formatRegistry[T]`.
- Comprehensive hardening sprint status reports in `docs/status/`.
- Graph DOMAIN_LANGUAGE updated with registry dispatch documentation.

## [0.8.0] - 2026-06-10

### Added

- **TUI keyboard navigation** — arrow keys, mouse scroll, click selection on dependency tree nodes.
- **`tui.SetCancelFunc`** — allows Ctrl+C to cancel workflow context via cancel function.
- **NOM secondary dependencies** — `DependenciesAccessor` and secondary parent labels in tree rendering.
- **NOM `SetDisplayMode`** — switch between NOM and Universal display modes.
- NOM/TUI golden file tests and event sequence tests.

### Changed

- All `panic()` calls eliminated from production code — replaced with error returns.
- NOM `AddActivity` made idempotent — prevents duplicate children.
- NOM dependency tree locking fixed — `DependencyTree` now properly synchronized.

### Fixed

- Timing cache race condition in async save.
- TUI help overlay and viewport scroll issues.
- TUI ticks now allowed in Idle state for NOM sync.
- Pre-registered activities preserved correctly.

## [0.7.0] - 2026-06-09

### Added

- **`nom/` module** — NOM-style real-time progress visualization with dependency trees, timing cache (CSV-persisted), and event-driven activity tracking. Zero imports from root module. `NOMSubscriber` implements `EventSubscriber` with string-based event routing and type-assertion accessor interfaces.
- **`tui/` module** — Bubble Tea interactive TUI for workflow progress display. `BubbleTeaProgressReporter` with state machine (`WorkflowState`: Idle→Running→Completed/Errored), step-based progress, and NOM integration. Depends on `nom/`.
- `TableData.Validate()` now rejects nil rows — catches `nil` in `Rows [][]string` before rendering.
- Race test for `RegisterFormatShapes` confirms thread-safety of the shape capability matrix.

### Changed

- **BREAKING**: `RenderTableData()` changed from variadic `opts ...RenderOptions` to single `opts RenderOptions` — only `opts[0]` was ever used, the variadic signature was misleading.
- `GraphRendererMixin` API refactored for cleaner method signatures.
- String escaping optimized across modules — `strings.NewReplacer` for single-pass replacements.
- File renames for naming consistency across the project.
- Transitive dependencies updated across all 15 modules.

### Fixed

- Gosec and wrapcheck lint violations resolved.
- Critical bugs and config gaps from comprehensive quality audit.
- Flaky `TestTimingCache_SaveAndLoad` — async `saveAsync()` goroutine now completes before test cleanup.

### Internal

- `go.work.example` and `AGENTS.md` updated for 15 modules (was 13).
- Coverage table updated: nom 93.1%, tui 84.2%.
- Nix configuration standardized with format and build checks.

## [0.6.3] - 2026-06-03

### Changed

- Updated `charmbracelet/ultraviolet` from `v0.6.0-20260525` to `v0.6.0-20260601` — includes fix for modified Kitty keyboard navigation/function key releases (affects `table/`, `examples/`, `integration/` modules via lipgloss/v2 transitive dependency).
- Updated `golang.org/x/exp` from `v0.0.0-20260527` to `v0.0.0-20260529`.
- Updated nixpkgs flake input to latest revision.

### Internal

- Eliminated all code clones at `art-dupl` threshold 30 across test files in `markup/`, `serialization/`, `table/`, `graph/`, `plantuml/`, `testhelpers/`, and root module.

## [0.6.2] - 2026-06-01

### Fixed

- All internal cross-module `go.mod` references upgraded from `v0.0.0` pseudo-versions to canonical `v0.6.2` tags across all 14 modules. Resolves the chicken-and-egg release issue where v0.6.1 was tagged before dependency versions were bumped.
- `integration/go.mod`: fixed `d2`, `graph`, `markup`, `plantuml`, `table` references from `v0.0.0` to `v0.6.2`.
- `plantuml/go.mod`: fixed `testhelpers/graphtest` reference from `v0.0.0-00010101000000-000000000000` to `v0.6.2`.
- `d2/go.mod`, `graph/go.mod`, `serialization/go.mod`: fixed `testhelpers/graphtest` references from `v0.0.0` to `v0.6.2`.
- `enum/go.mod`, `testhelpers/graphtest/go.mod`: fixed root and testhelpers references from `v0.0.0` to `v0.6.2`.

### Changed

- Mono-version tagging policy documented in `AGENTS.md` — all 14 modules release in lockstep.

### Added

- `docs/research/go-error-family-adoption-report.html` — comprehensive PRO/CONTRA analysis evaluating `github.com/larsartmann/go-error-family v0.3.0` adoption. Verdict: Do Not Adopt (Yet); Strategy B recommended (add to `examples/` module only).

## [0.6.1] - 2026-05-30

### Added

- **Footer row** (`TableData.Footer []string`) — optional totals/summary row on `TableData`. Tabular renderers render it visually: CSV/TSV append as last row, HTML uses `<tfoot>` with `footer-cell` CSS class, XML uses `<footer>`, Markdown adds separator + bold row (with column alignment), AsciiDoc appends footer row, Terminal Table uses bold styling. Data formats (JSON/YAML/TOML/JSONL) skip footer.
- `TableData.GetFooter()`, `TableData.HasFooter()`, `TableDataStore.SetFooter()`, `TableDataStore.HasFooter()` — accessor methods for footer row.
- `TableData.Validate()` — validates footer column count matches headers. Returns `errColumnMismatch` on mismatch. Wired into `RenderTableData()` for automatic validation.
- `MarkdownTable.SetFooter()` — sets footer row on Markdown table renderer (inherits column alignment).
- `table.SetFooter()` — adds bold-styled footer row to lipgloss terminal table. Tracks `footerRowIndex` for correct bold styling on multiple calls.
- `table.FooterProvider` — optional interface checked by `FromTableData()` for automatic footer styling.
- `CSVWriter.WriteFooter()`, `TSVWriter.WriteFooter()` — explicit footer methods for streaming delimited output.
- Package doc.go files for 8 packages (output, delimited, d2, graph, markup, plantuml, serialization, testhelpers) — pkg.go.dev now shows proper package documentation.
- GoDoc examples for `Format.IsValid`, `ParseFormat`, `ColorMode`, `Shape`, `TableData.Validate`, `MustRender`.
- GoDoc comments on all exported struct fields in graph, tree, and d2 types (40+ fields).

### Changed

- `delimited.marshalFromTableData()` — extracted shared helper from `MarshalCSVFromTableData` and `MarshalTSVFromTableData`, eliminating ~70 lines of duplication.
- HTML footer cells now use `class="footer-cell"` for CSS targeting (both `HTMLRenderer` and `StreamingHTMLRenderer`).
- All 14 modules unified to `go 1.26.3`.
- `table.SetFooter()` now correctly tracks `footerRowIndex` — only the last footer row receives bold styling.
- Root module test coverage improved from 88.6% to 96.1%.

### Fixed

- `MarkdownTable.AsTableRenderer()` — adapter wrapping fluent MarkdownTable API as void-returning `TableRenderer` interface.
- `table.Table.AsTableRenderer()` — adapter wrapping lipgloss table builder as `TableRenderer` interface.
- `table.WithFooterStyle(func(lipgloss.Style) lipgloss.Style)` — composable footer styling for lipgloss tables.
- Alignment constants (`AlignmentLeft/Right/Center`) unexported to `alignmentLeft/Right/Center` — were documented as unexported but actually exported.
- `UnsupportedFormatError.Unwrap()` removed — returned nil, semantically identical to not having it.
- ADR 004: Footer row design decision record.
- Coverage: gentest 80.8%→96.2%, integration 82.8%→95.5%, table 85.5%→100%, serialization 89.0%→91.4%.
- `table/table_test.go` split into `table/table_test.go` + `table/color_test.go` (391→274 lines, under 350-line limit).
- GoDoc on all exported testhelpers symbols: `ErrTest`, `ErrorRenderer`, `FixedRenderer`, `ErrWrite`, `ErrorWriter`, `WriteNThenFailWriter`.
- Package doc added to `testhelpers/graphtest`.
- `integration/go.mod` root dep reference fixed from `v0.5.0` to `v0.0.0`.
- AsciiDoc renderer now uses `HasFooter()` consistently with other renderers.
- `TestBrandedIDFormat` updated for go-branded-id v0.3.0 `%#v` output.

## [0.6.0] - 2026-05-25

### Added

- **JSONL** (`jsonl` format) — JSON Lines output, one JSON object per line. `serialization.NewJSONLTableRenderer()`, `serialization.MarshalJSONLFromTableData()`, `serialization.NewJSONLWriter()`. Supports `ShapeTable`.
- **AsciiDoc** (`asciidoc` format) — AsciiDoc table output. `markup.NewAsciiDocTableRenderer()`, `markup.MarshalAsciiDocFromTableData()`. Supports `ShapeTable`.
- **TOML** (`toml` format) — TOML serialization with table and tree support. `serialization.MarshalTOML()`, `serialization.UnmarshalTOML()`, `serialization.NewTOMLTableRenderer()`, `serialization.NewTOMLTreeRenderer()`. Supports `ShapeTable`, `ShapeTree`. Uses `github.com/pelletier/go-toml/v2`.
- **PlantUML** (`plantuml` format) — PlantUML component diagrams. `plantuml.NewPlantUMLDiagram()`, `plantuml.PlantUMLFromTableData()`, `plantuml.PlantUMLFromTree()`. Supports `ShapeTable`, `ShapeGraph`. New independent `plantuml/` module with zero external dependencies.
- 4 new `Format` constants: `FormatJSONL`, `FormatAsciiDoc`, `FormatTOML`, `FormatPlantUML` — 16 formats total.
- Shape capability matrix expanded: JSONL and AsciiDoc support `ShapeTable`; TOML supports `ShapeTable` + `ShapeTree`; PlantUML supports `ShapeTable` + `ShapeGraph`.
- `JSONTableRenderer` — renders `TableData` as a JSON array of objects (implements `Renderer` + `TableRenderer`)
- `YAMLTableRenderer` — renders `TableData` as a YAML sequence of mappings (implements `Renderer` + `TableRenderer`)
- `TableData.ToMapSlice()` — converts tabular data to `[]map[string]string` for serialization
- `UnsupportedFormatError` — renamed from `ErrUnsupportedFormat` (follows Go naming conventions)
- `TableDataMarshaler` registry — sub-modules register via `init()`, root has zero sub-module imports
- `TableDataStore` — exported from root for cross-module embedding
- `RenderTableData` now accepts `RenderOptions.ColorMode` to control ANSI color output for terminal renderers.
- `table.New()` accepts `WithColorMode(ColorMode)` functional option — lipgloss styles conditionally applied based on terminal detection.
- `ASCIITreeRenderer.SetColorMode(ColorMode)` — depth-based ANSI color cycling, bold labels, dim connectors, cyan metadata.
- `MarkdownTable.SetColorMode(ColorMode)` — bold headers, dim separators when terminal detected.
- ColorMode auto-detection respects `NO_COLOR`, `CI`, `GITHUB_ACTIONS`, `GITLAB_CI`, `JENKINS_URL`, `BUILDKITE`, `GO_OUTPUT_FORCE_COLOR`, `FORCE_COLOR` env vars.
- `MarshalFormat()`, `UnmarshalFormat()`, `MarshalJSONIndent()` — exported helpers used by serialization/ and markup/ (BrandedValue removed)
- `flake.nix` — Nix flake with devShell (Go 1.26.2, golangci-lint, gopls), treefmt-nix formatter, git-hooks.nix
- `.envrc` — direnv integration for automatic `nix develop` on cd
- Depguard whitelist for `examples/` module (scoped `examples/**/*.go` rule)
- CI: golangci-lint v2 (`github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest`)

### Changed

- **BREAKING**: CSV and TSV writers moved to `delimited/` sub-module — `output.NewCSVWriter` → `delimited.NewCSVWriter`, `output.NewTSVWriter` → `delimited.NewTSVWriter`. Import `github.com/larsartmann/go-output/delimited`.
- **BREAKING**: JSON and YAML marshalers/renderers moved to `serialization/` sub-module — `output.MarshalJSON` → `serialization.MarshalJSON`, `output.NewJSONTableRenderer` → `serialization.NewJSONTableRenderer`, etc. Import `github.com/larsartmann/go-output/serialization`.
- **BREAKING**: XML, HTML, and StreamingHTML renderers moved to `markup/` sub-module — `output.NewHTMLRenderer` → `markup.NewHTMLRenderer`, `output.MarshalXMLFromTableData` → `markup.MarshalXMLFromTableData`, etc. Import `github.com/larsartmann/go-output/markup`.
- **BREAKING**: D2 diagram types moved to `d2/` sub-module — `output.D2Node` → `d2.D2Node`, `output.NewD2Renderer` → `d2.NewD2Diagram`, etc. Import `github.com/larsartmann/go-output/d2`.
- **BREAKING**: DOT and Mermaid renderers moved to `graph/` sub-module — `output.DOTFromTableData` → `graph.DOTFromTableData`, `output.MermaidFromTableData` → `graph.MermaidFromTableData`. Import `github.com/larsartmann/go-output/graph`.
- `RenderTableData` now returns `UnsupportedFormatError` for D2, Mermaid, and DOT formats (use sub-module constructors directly).
- `RenderTableData` uses registry-based dispatch via `TableDataMarshaler` — sub-modules register via `init()`. Root has zero sub-module imports.
- `RenderTableData` — all writer errors now wrapped with `fmt.Errorf("write X: %w", err)` for pinpoint failure reporting
- `tableDataBase` exported as `TableDataStore` with `Data()` getter — enables cross-module embedding.
- `marshal()`, `unmarshal()`, `brandedValue()` exported as `MarshalFormat()`, `UnmarshalFormat()`, `BrandedValue()` — used by serialization/ and markup/.
- Multi-module workspace: 13 independent modules (see ADR 001, ADR 003).
- Root production code has zero imports from sub-modules (`delimited`, `serialization`, `markup`, `d2`, `graph`, `table`, `plantuml`).
- Root production code has zero `go-faster/yaml`, zero `go-toml/v2`, and zero `escape` imports (isolated in `serialization/` and `markup/`).
- `FilledStrings` — uses `slices.Repeat` (Go 1.26 stdlib) instead of manual make+for loop
- `NewBrandedID` — simplified from `id.NewID[Brand, string](value)` to `id.NewID[Brand](value)` (inferred type arg)
- Added `Nodes()`, `Edges()`, `NodesPtr()`, `EdgesPtr()` accessor methods to `GraphBuilder` for cross-package use
- `enum/enum_test.go` no longer imports `internal/gentest` (inlined helper)
- `.gitignore` — added `result` and `.direnv/` for Nix artifacts
- Deduplication sprints reduced code clones from 44 → 26 (41% total reduction)

### Removed

- **BREAKING**: `format_deprecated.go` removed — `OutputFormat`, `FormatCategory`, `ParseOutputFormat`, `IsTableFormat()`, `IsTreeFormat()`, `IsGraphFormat()`, `Category()` all removed. Use `Format`, `Shape`, `ParseFormat()`, `Supports(Shape*)`, `Shapes()` instead.
- **BREAKING**: `sort/` module removed — `ByField` is trivially replaceable with `slices.SortStableFunc` + `cmp.Compare` from stdlib.
- **BREAKING**: `registry.go` removed — `Register()`, `Create()`, `Unregister()`, `RegisteredFormats()`, `IsRegistered()` all removed. Use direct constructors (`d2.NewD2Diagram()`, `serialization.NewJSONTableRenderer()`, etc.) instead.
- **BREAKING**: `SortBy` enum removed from root — `sort.go`, `ParseSortBy()`, `SortBy*` constants all removed. Zero external callers.
- **BREAKING**: `FilledStrings()` removed — use `slices.Repeat` (Go 1.26 stdlib) instead.
- **BREAKING**: `BrandedValue()` removed from `marshal.go` — zero callers after sub-module extraction.
- **BREAKING**: `MermaidFlowchartRenderer` and `MermaidTreeRenderer` removed — use `MermaidFromTableData` and `MermaidFromTree` instead.
- `gci` formatter removed from `.golangci.yml` (conflicted with `goimports` on local-prefix grouping in sub-modules).
- `ErrUnsupportedFormat` — renamed to `UnsupportedFormatError` (breaking change).
- `TestContainsString` in graph/ — tested stdlib `strings.Contains` (zero value).

## [0.4.0] - 2026-05-17

### Added

- MIT license (replaced PROPRIETARY)
- README.md rewritten for general audience and public launch
- 27 doc comments on exported symbols across `d2_enum.go`, `color.go`, `graph.go`, `sort.go`, `enum/enum.go`
- `Shape` type with `ShapeTable`/`ShapeTree`/`ShapeGraph` constants
- `formatCapabilities` map — single source of truth for format-to-shape mapping
- `Format.Supports(Shape)`, `Format.Shapes()`, `FormatsForShape(Shape)` methods
- `ParseShape()`, `Shape.IsValid()`, `Shape.AllowedValues()`, `Shape.String()` enum methods
- `ErrInvalidShape` sentinel error
- `AllShapes` slice for shape iteration
- ADR 002: Shape capability matrix decision record

### Changed

- `FormatCategory`, `IsTableFormat()`, `IsTreeFormat()`, `IsGraphFormat()`, `Category()` deprecated — use `Supports(Shape)` instead
- `TreeNode` and `TreeOutputRenderer` extracted from `format.go` to `tree.go`
- `TableData`, `RowEdge`, and `tableDataBase` extracted from `format.go`/`html.go` to `tabledata.go`
- `GraphBuilder` moved from `dot.go` to `graph.go`
- `format.go` reduced from 373 to 291 lines (under 350-line limit)
- `dot.go` reduced from 253 to 199 lines

### Removed

- `PLAN.md` — stale duplicate of AGENTS.md with incorrect info

## [0.3.0] - 2026-05-13

### Added

- Multi-module workspace: `enum/`, `escape/`, `cmdguard/`, `table/`, `sort/`, `integration/`, `examples/`
- `enum` package with generic `Parse`, `Contains`, `AllowedStrings`, `AllowedValues` utilities
- `escape` package with format-specific HTML/XML escaping (using stdlib `html.EscapeString`)
- `cmdguard` package with generic `EnumFlag[T]` CLI flag parser
- `table` package with lipgloss-styled terminal tables (isolated from root)
- Branded ID types via `github.com/larsartmann/go-branded-id` for D2NodeID, TreeNodeID, etc.
- ADR 001: Multi-module workspace decision record
- `go.work` support for local development (gitignored)
- `FormatTSV` constant and TSV formatter implementation
- `FormatXML` constant and XML formatter (`MarshalXML`, `MarshalXMLIndent`, `XMLWriter`, `MarshalXMLFromTableData`)

### Changed

- `ParseFormat`, `ParseSortBy`, `ParseColorMode` refactored to use `enum` helpers
- `AllowedValues()` methods refactored to use `enum` helpers
- `escape/` uses `html.EscapeString()` from stdlib instead of custom implementation
- Go toolchain updated to 1.26+
- `sort/` deprecated with notice pointing to `slices.SortStableFunc` + `cmp.Compare`
- Format classification uses map-based lookup instead of switch statements

### Deprecated

- `OutputFormat` type alias — will be removed in v2.0
- `OutputFormat*` constants — will be removed in v2.0
- `ParseOutputFormat()` function — will be removed in v2.0
- `sort.Sorter[T]` — use stdlib `slices.SortStableFunc` instead

## [0.2.0] - 2026-04-30

### Changed

- Updated dependencies (`charmbracelet/x/exp/golden`)

## [0.1.0] - 2026-01-01

### Added

- Initial release with 12 output formats: Table, JSON, CSV, TSV, Markdown, XML, YAML, HTML, Tree, D2, Mermaid, DOT
- `Renderer` interface with `Render() (string, error)`
- `TableRenderer` interface with `SetHeaders`/`AddRow`
- `GraphRenderer` interface with `SetNodes`/`SetEdges`
- `TreeOutputRenderer` interface with `SetRoot`
- `StreamingRenderer` interface with `Stream(io.Writer)`
- `ColorMode` enum (Auto/Always/Never) with terminal detection
- `SortBy` enum for sort field selection
- Opt-in renderer registry (`Register`/`Create`)
- D2 diagram renderer with shapes, arrows, SQL tables, classes, user journeys
- DOT/Graphviz renderer with `GraphBuilder`
- Mermaid flowchart renderer
- HTML table renderer with escaping
- Streaming HTML renderer for large datasets
- `MustRender(r)` helper for tests/examples
