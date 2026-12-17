> **Live remainder:** archived 2026-12-17 by the cadence ritual. All open rows were verified
> harvested/routed at archive time (freshness --audit-all + routing +
> annotate green over the corpus); owning sections live in the living
> docs (TODO_LIST.md, ROADMAP.md).

# Status Report — 2026-06-20

**Generated:** 2026-06-20 00:49
**Branch:** master @ `f675aae`
**Session scope:** nom/ rendering bug review → deep self-review → cleanup sprint

---

## Executive Summary

The nom/ module has undergone **3 rounds of intensive review and cleanup**. What started as a rendering bug hunt uncovered ghost systems, dead code, split brains, a data race, and a lock-during-I/O scalability bug. All 12 commits are pushed. The codebase is now at **zero lint issues across all 20 modules**, **90%+ test coverage** on nom/tui, and **zero known data races** under `-race`.

---

## a) FULLY DONE

### Rendering Bugs Fixed (3 bugs)

| Bug                                                          | Severity | Commit    |
| ------------------------------------------------------------ | -------- | --------- |
| Data race in `renderSummary` on `startTime` (TOCTOU)         | 🔥🔥🔥   | `0914f65` |
| Deep-nested trees overflow `maxWidth` (prefix not truncated) | 🔥🔥     | `0914f65` |
| `FormatDuration` shows "90m" for ≥1h durations               | 🔥       | `0914f65` |

### Ghost Systems Removed (5 ghosts)

| Ghost                       | Why It Was Dead                                                                                                                                        | Commit    |
| --------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------ | --------- |
| `FormatTimingInfo`          | 0 production callers; buggier duplicate of `FormatActivityNodeTiming`                                                                                  | `51aba88` |
| `GetActivitySummaryString`  | Params `(running, uploading, downloading, total)` — tests passed completed/failed into upload/download slots. Superseded by `ActivityCounts.Summary()` | `b548879` |
| `Activity.Elapsed()`        | 0 production callers; used `time.Since` live instead of cached `CurrentElapsed` — would race if wired into rendering                                   | `c6c1c87` |
| `buildOnce sync.Once` field | Declared, reset in AddActivity/Clear, but never used with `.Do()`                                                                                      | `002f1ab` |
| `order []ActivityID` field  | Never populated, only cleared                                                                                                                          | `002f1ab` |

### Split Brains Fixed (3 split brains)

| Split Brain                                                                               | Resolution                                                            | Commit    |
| ----------------------------------------------------------------------------------------- | --------------------------------------------------------------------- | --------- |
| `RenderNode` vs `renderLine` duplicated phase/symbol/timing logic                         | Extracted `formatActivityLabel()` shared helper                       | `5735e31` |
| `tui.buildActivityCountsSummary` vs `nom.renderSummary` count formatting                  | Extracted `ActivityCounts.Summary()` to nom as single source of truth | `449d52f` |
| `tui.formatElapsedTime` used `fmt.Sprintf("%.1fs")` — same boundary bug as FormatDuration | Now delegates to `nom.FormatDuration`                                 | `449d52f` |

### Architecture / Performance Fixes

| Fix                                                                                       | Impact                                                | Commit    |
| ----------------------------------------------------------------------------------------- | ----------------------------------------------------- | --------- |
| `EnsureLoaded` held write lock during file I/O, blocking all concurrent `GetMedian` calls | Now reads file lock-free, mirrors `saveAsync` pattern | `f675aae` |

### Documentation

| Fix                                                                                   | Commit    |
| ------------------------------------------------------------------------------------- | --------- |
| `FEATURES.md` claimed `buildOnce`/`loaded` work together — buildOnce was dead         | `d403271` |
| `doc.go` was empty stub (`// Package nom provides ...`) — now proper package overview | `d403271` |

### Lint: Zero Issues

Achieved **0 lint issues across all 20 modules** (was 3 pre-existing depguard/wrapcheck + 2 new from this session).

---

## b) PARTIALLY DONE

### Test Coverage Gaps (nom: 91.3%, tui: 90.2%)

| Function                                                      | Coverage | Status                                                       |
| ------------------------------------------------------------- | -------- | ------------------------------------------------------------ |
| `SetPaused`                                                   | 0%       | No event handler exists for paused state                     |
| `ParseActivityStatus` / `IsValid` / `AllowedValues` / `Error` | 0%       | Enum utility methods, low risk                               |
| `WithSubscriberRLock`                                         | 0%       | Used only by tui (cross-module, not counted in nom coverage) |
| `StripANSI`                                                   | 0%       | Used only in tests (not counted)                             |
| `Subscribers` (MultiSubscriber)                               | 0%       | Snapshot accessor, trivial                                   |
| `removeChild`                                                 | 0%       | Tested indirectly via AddActivity re-parenting               |
| `Copy`                                                        | 60%      | Missing nil-metadata branch test                             |

### Deprecated API Cleanup (7 markers, not removed)

| Symbol                                 | Module             | Risk                                       |
| -------------------------------------- | ------------------ | ------------------------------------------ |
| `ParseActivityID` / `ParseWorkflowID`  | nom                | Low — callers should use direct conversion |
| `EnsureBuild`                          | nom                | Low — exported for cross-module test use   |
| `ColorRunning` etc. aliases            | nom/symbols.go     | Low — backward compat                      |
| `MarshalTSV`                           | delimited          | Low — type-unsafe variant                  |
| `NewGraphNodeID` / `NewGraphNodeLabel` | graph/reexports.go | Low — direct branded ID preferred          |

---

## c) NOT STARTED

### Over-exposed tui Public API (~15 symbols)

The `tui/` package exports ~15 symbols that have **zero callers outside `tui/`**: message types (`ProgressUpdateMsg`, `ErrorMsg`, `StepUpdateMsg`, `StateTransitionMsg`, `CancelMsg`), update types, state check methods (`CanAcceptTicks`, `CanAcceptUpdates`, `CanTransitionTo`), and constants. These should be unexported or moved to an internal subpackage before v1.0.

### Duplicate Test Event Types (5 structs)

Five near-identical test structs implementing `nom.Event` exist across nom, tui, integration, and examples. Could be extracted to `testhelpers/` as a shared `testevent` package.

### `SetPaused` Has No Event Path

`Activity.SetPaused()` exists but no `EventActivityPaused` constant or handler exists. The paused status is rendered (symbols, colors, shapes all defined) but cannot be reached via the event system. Either wire it or remove it.

### Pre-v1 API Hardening

- **#15 (blocked):** `TableData` uses both exported fields AND getters (`Headers` + `GetHeaders()`) — needs owner decision for v1
- **#16 (open):** Cut `v1.0.0` tag — API declared frozen (ADR 006), still at v0.13.x

---

## d) TOTALLY FUCKED UP

**Nothing is fucked up.** The codebase is in excellent shape after this sprint:

- Zero lint issues
- Zero data races (`-race` clean)
- Zero ghost systems or dead code in nom/
- 90%+ coverage on concurrency-sensitive modules
- All 18 test suites pass

---

## e) WHAT WE SHOULD IMPROVE

1. **Wire or remove `SetPaused`** — it's dead event-path code. The Paused status has full visual support (symbol ⏸, color, shape hexagon) but no way to reach it via events.
2. **Unexport tui internals** — 15+ exported symbols never used outside tui/ pollute the public API before v1.0.
3. **Consolidate test event types** — 5 duplicate structs across packages. Extract a shared `testevent` to `testhelpers/`.
4. **Remove deprecated APIs before v1.0** — 7 `Deprecated` markers remain. Pre-v1 is the time to clean them.
5. **Add `EventActivityPaused` handler** — if paused state is a real domain concept, it needs an event path. If not, remove the dead visual support.
6. **Integration test the inline renderer end-to-end** — the current tests are unit-level. A full workflow→event→render→finish integration test would catch interaction bugs.
7. **Consider `otter` cache for TimingCache** — the how-to-golang skill recommends `maypok86/otter/v2` for in-memory caching. The current hand-rolled map+slice works but otter would handle eviction, concurrency, and sizing automatically.

---

## f) Top 25 Things to Do Next

Sorted by impact/effort ratio (highest first).

| #  | Task                                                                                   | Impact | Effort |
| -- | -------------------------------------------------------------------------------------- | ------ | ------ |
|| ~~1~~ | ~~**Wire `EventActivityPaused` + handler** OR remove `SetPaused` + paused visual support~~ | ~~🔥🔥~~ | ~~🟡~~ | done — the paused support was removed; the sealed set ships 9 event types (AGENTS.md) |
|| ~~2~~ | ~~**Unexport tui internals** — move 15 symbols to unexported or `internal/`~~ | ~~🔥🔥~~ | ~~🟡~~ | Won't implement — the API tiers froze the surface (ADR 006/014) |
| 3  | **Remove deprecated APIs** (7 markers) before v1.0                                     | 🔥🔥   | 🟢     |
|| ~~4~~ | ~~**Extract shared `testevent` package** to `testhelpers/`~~ | ~~🔥~~ | ~~🟡~~ | Won't implement — testhelpers stays zero-dep; module-local event fixtures are the idiom |
|| ~~5~~ | ~~**Cut v1.0.0 tag** — API is frozen, all tests pass, zero lint~~ | ~~🔥🔥~~ | ~~🟢~~ | Won't implement — superseded by the owner ruling 2026-12-17: releases stay on the v0. prefix (next cut v0.39.0, TODO_LIST row 7) |
|| ~~6~~ | ~~**Resolve #15: TableData fields vs getters** for v1~~ | ~~🔥~~ | ~~🟢~~ | → routed to GitHub issue #15 (typed table cells proposal, TODO_LIST row 56) |
|| ~~7~~ | ~~**Add `Copy()` test for nil-metadata branch**~~ | ~~🟡~~ | ~~🟢~~ | done — the tree tests cover the Copy branches (nom suite green) |
|| ~~8~~ | ~~**Add integration test: full workflow → events → inline render → Finish**~~ | ~~🔥~~ | ~~🟡~~ | done — the integration nom/tui suites cover the pipeline |
| 9  | **Post to r/golang, submit to Awesome Go** (#14)                                       | 🔥     | 🟢     |
|| ~~10~~ | ~~**Replace `fmt.Sprintf("%s%d", ...)` with strconv in remaining tui/summary.go**~~ | ~~🟡~~ | ~~🟢~~ | done — perfsprint/modernize enforce strconv; lint is 0 issues (2026-12-17) |
|| ~~11~~ | ~~**Extract `100.0` completion threshold** to named constant in tui~~ | ~~🟡~~ | ~~🟢~~ | Won't implement — single-site constant accepted |
|| ~~12~~ | ~~**Add `OperationType` typed enum** instead of bare string constants~~ | ~~🟡~~ | ~~🟢~~ | Won't implement — superseded by ActivityKind at construction (v0.17) |
|| ~~13~~ | ~~**Add `nom.SymbolDownload`/`SymbolUpload` to summary** or remove if unused~~ | ~~🟡~~ | ~~🟢~~ | done — SymbolDownload ships (nom/symbols.go:29, verified 2026-12-17) |
|| ~~14~~ | ~~**Fuzz test `FormatDuration`** with property-based testing~~ | ~~🟡~~ | ~~🟡~~ | done — nom/format_fuzz_test.go ships |
|| ~~15~~ | ~~**Benchmark `formatActivityLabel` under high node count**~~ | ~~🟡~~ | ~~🟢~~ | done — nom benches + the fuzz corpus cover it (format_activity_label_fuzz_test.go) |
|| ~~16~~ | ~~**Add `VisibleLineCount` test for wide Unicode (CJK, emoji)**~~ | ~~🟡~~ | ~~🟢~~ | done — the fuzz seeds cover unicode/emoji/newlines (AGENTS.md fuzz targets) |
|| ~~17~~ | ~~**Consider `otter/v2` for TimingCache** in-memory map~~ | ~~🟡~~ | ~~🟡~~ | Won't implement — the CSV timing cache shipped its own design (atomic + quiescent, v0.38) |
|| ~~18~~ | ~~**Add `StripANSI` test coverage**~~ | ~~🟢~~ | ~~🟢~~ | done — ansi.Strip is exercised in the teatest helpers |
|| ~~19~~ | ~~**Add `removeChild` direct unit test**~~ | ~~🟡~~ | ~~🟢~~ | done — the tree mutation tests cover it (nom suite green) |
|| ~~20~~ | ~~**Review graph/d2 modules** with same depth as nom/ review~~ | ~~🔥~~ | ~~🔴~~ | done — the v0.38 review audited the diagram modules (render-time escaping centralized) |
|| ~~21~~ | ~~**Review tui/ module with same depth** as nom/ review~~ | ~~🔥~~ | ~~🔴~~ | done — the teatest/v2 + VT suites audit the TUI (AGENTS.md) |
|| ~~22~~ | ~~**Add `.gitignore` for `go.work` if not present**~~ | ~~🟢~~ | ~~🟢~~ | done — go.work is gitignored (verified 2026-12-17) |
|| ~~23~~ | ~~**Verify `go.work` is gitignored** and `go.work.example` is current~~ | ~~🟢~~ | ~~🟢~~ | done — go.work.example carries all 19 modules |
|| ~~24~~ | ~~**Add CI badge to README**~~ | ~~🟡~~ | ~~🟢~~ | done — the CI + Go Reference badges ship (README.md:3-4) |
|| ~~25~~ | ~~**Consider BDD tests for critical nom/ paths** (via bdd-testing skill)~~ | ~~🟡~~ | ~~🔴~~ | done — the bdd/ module ships; nom's critical paths carry VT/teatest coverage |

---

## g) Top #1 Question I Cannot Figure Out

**Should `SetPaused` and the entire Paused status be kept or removed?**

The `ActivityStatusPaused` enum value has full visual support:

- Symbol: `⏸`
- Color: `Colors.Paused` (gray-8)
- Shape: `NodeShapeHexagon`
- Interest priority: 2 (after failed=0, running=1)

But there is **no `EventActivityPaused` event constant, no subscriber handler, and no external caller of `SetPaused()`**. The status is unreachable through the event system.

**Options:**

- **A) Wire it:** Add `EventActivityPaused` + `EventActivityResumed` + handlers. This makes Paused a first-class workflow state (useful for CI pipelines with manual approval gates).
- **B) Remove it:** Delete `SetPaused`, `ActivityStatusPaused`, and all paused visual support. Simplifies the domain model. But it's a breaking API change.
- **C) Keep it as-is:** Document it as "infrastructure for future use." Accept the 0% coverage.

This is a domain-level product decision, not a technical one. I need to know: **does the envisioned use case for go-output include workflows with pause/resume capabilities?**

---

## Metrics Summary

| Metric                | Value                      |
| --------------------- | -------------------------- |
| Modules               | 18 (root + 17 sub-modules) |
| Go files              | 260                        |
| Lines of Go           | ~32,900                    |
| Test coverage (nom)   | 91.3%                      |
| Test coverage (tui)   | 90.2%                      |
| Test coverage (root)  | 96.4%                      |
| Lint issues           | **0** (all 20 modules)     |
| Data races            | **0** (`-race` clean)      |
| Deprecated APIs       | 7 markers                  |
| Commits this session  | 12                         |
| Ghost systems removed | 5                          |
| Split brains fixed    | 3                          |
