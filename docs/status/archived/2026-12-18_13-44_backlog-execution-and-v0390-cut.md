> **Live remainder:** archived 2026-12-18 by the cadence ritual. All open rows were verified
> harvested/routed at archive time (freshness --audit-all + routing +
> annotate green over the corpus); owning sections live in the living
> docs (TODO_LIST.md, ROADMAP.md).

# Backlog Execution + v0.39.0 Cut — 2026-12-18 (grind session)

> **Live remainder:** none — every actionable item is a TODO_LIST row (1, 4, 8, 9, 15, 65, 67); the release cut is done locally and awaits the owner's push.

Closes the "get your WHOLE back list done" directive. The full TODO_LIST
(65 open rows at session start) was worked to **7 remaining rows**, all
owner-gated or upstream-blocked, and **v0.39.0 is cut locally** (17
annotated tags, all pre-tag gates green, **not pushed**).

## What landed

- **daghtml improvement pass (rows 24/31/34–55/57/58)** — the whole
  interrupted pass: `DAG.Validate` + findings notice, options API
  (`WithDirection`/`WithEdgeLabels`/`WithLegend`/`WithNonce`/`WithSearchable`/
  `WithEmptyHint`, typed `*InvalidOptionError`), streaming `Write`,
  pinch-midpoint + touchend re-arm fixes, keyboard nav + aria-live region,
  adaptive barycenter (1,000-node layout: 57 ms), label clipping via
  `getComputedTextLength`, light theme, print stylesheet, view-box
  deep-links, `FuzzDagToJSON` (455K execs clean; invalid UTF-8 is a
  documented rejection path), Node harness in CI, 2 misleading test
  renames, `examples/daghtml`, layout-constants docs, CHANGELOG entry.
- **TUI ↔ daghtml wiring (row 52)** — `H` key exports the live tree as an
  interactive daghtml page; VT harnesses (nom + tui) migrated to
  `charm.land/cvt`.
- **Website (rows 2/3/51)** — `/daghtml` page + library-rendered demo
  asset (16 pages, build + typecheck green); contrast audit AA+/AAA both
  themes; the hero already uses pre-baked gradients (row 3's ask).
- **Dependabot (row 5)** — all 13 PRs triaged: 12 bumps landed locally
  (golden v0.1.0 ×8, bubbletea/lipgloss/ansi/vt groups, ginkgo/gomega)
  with green per-module tests; starlight declined per exact-pin policy.
- **Release engineering (rows 7/10/11/12)** — `v0.39.0` cut locally
  through the full battery; the pre-tag gate caught 8 nom lint findings
  and 1 examples golines line before the tag; d2's two v0.0.0 sentinels
  (a 2026-08 sweep miss) found and bumped; sibling pins re-pointed at
  v0.39.0 (step 2b); zero sentinels fleet-wide.
- **Docs corpus (rows 59/60/63/64/66)** — 10-sample verdict audit (5/5
  deep-checked hold), sibling-dispatch ledger, preflight warns documented
  as deliberate non-fixes, quarterly probe scheduled, zero-drift idea
  scheduled; the morning's 05-25 report struck (44 items) and archived.
- **Design (row 56)** — ADR 0015 (typed table cells, v1-scoped) + issue
  #15 reply.

## Owner-gated next actions (the 7 remaining rows)

1. **Push the release**: `git push origin v0.39.0` (root tag ALONE first
   — that fires release.yml; it creates the 16 submodule tags + the
   GitHub Release + the website redeploy), then push `master` for the
   pin-bump commit.
2. Demo video (row 1) — creative production, needs its own session.
3. Fleet stragglers launch/de-list (row 4) + community posts (row 8) —
   Firebase console / owner accounts.
4. Row 9 verifies the release workflow end-to-end on the next tag push.
5. Row 15 drops the interim workarounds when BuildFlow #72/#73 land.
6. Row 65: the three owner decisions (sibling dispatch, brotli, verdict
   standard) — answered in the morning report §g.
7. Row 67: 45-min triage of the 18 new strict art-dupl groups.

## §f — harvested items

Everything actionable below is already a TODO_LIST row; nothing new is
harvested from this report.
