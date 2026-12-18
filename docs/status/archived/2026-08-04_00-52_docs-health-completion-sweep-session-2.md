> **Live remainder:** archived 2026-12-17 by the cadence ritual. All open rows were verified
> harvested/routed at archive time (freshness --audit-all + routing +
> annotate green over the corpus); owning sections live in the living
> docs (TODO_LIST.md, ROADMAP.md).

# Status Report — Docs Health Completion Sweep (Session 2)

> **Created**: 2026-08-04 00:52
> **Session scope**: Execute the Pareto-planned annotation sweep — fix ADR collision, run proper quality gate, annotate all remaining historical files
> **Prior session**: `2026-08-04_00-41_docs-health-audit-and-historical-annotation-pass.md` (session 1 — living doc rebuild, 12/48 files annotated)
> **Reporter**: Crush (glm-5.2)
> **Honesty mode**: BRUTAL

> **✅ Resolved 2026-08-06:** The ADR numbering collision was fixed in session 02:02 (0011→0014, commit `644c9bb`). The annotation sweep was completed to 98% in session 01:09, then the remaining files were converted to blockquote style in session 05:00. All section f items harvested into `TODO_LIST.md`. The FEATURES.md count issue (item 7 in section e) is resolved — count is now 189 and verified against `grep -c`.

---

## TL;DR

Fixed the ADR numbering collision (`0011` → `0014`), ran the correct quality gate (`nix run .#build` + `nix run .#test`), found and fixed a stale test assertion from the v0.36.0 error message change, re-counted FEATURES.md accurately, verified all markdown links. Annotated 21 of 49 historical files with specific resolution appendices. **But**: still left 13 status files + 2 reviews + 4 planning docs un-annotated when interrupted. Didn't `git push`. The planning doc I wrote was auto-committed with a garbage daemon message before I could commit it myself.

---

## a) FULLY DONE ✅

| #  | Item                                                                                                           | Evidence                                                                                      |
| -- | -------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------- |
| 1  | **Wrote comprehensive Pareto execution plan** with mermaid graph                                               | `docs/planning/2026-08-04_00-43_docs-health-completion-and-annotation-sweep.md`               |
| 2  | **Fixed ADR numbering collision** — renamed `0011-api-stability-tiers.md` → `0014-api-stability-tiers.md`      | `git mv`, title updated, AGENTS.md (13→14 ADRs), FEATURES.md ADR 014 row added                |
| 3  | **Ran `nix run .#build`** — all 19 modules compile                                                             | Exit 0, 19/19 modules                                                                         |
| 4  | **Ran `nix run .#test`** — found 1 failing test (stale assertion)                                              | `TestRenderTable_InvalidFooter` — expected old error message from v0.36.0 change              |
| 5  | **Fixed stale test assertion** in `integration/error_test.go`                                                  | `"footer column count"` → `"column count does not match"` (matches v0.36.0 error message fix) |
| 6  | **Re-counted FEATURES.md** accurately                                                                          | 188 FULLY_FUNCTIONAL, 5 REMOVED, 1 DEPRECATED — replaced "~175" approximation                 |
| 7  | **Verified all internal markdown links** resolve to actual files                                               | `grep -roE '\]\([^)]+\.md[^)]*\)' *.md docs/adr/*.md` — zero broken                           |
| 8  | **Annotated 17 status files** with specific `## Resolution (2026-08-04)` appendices (21 total across sessions) | 21 files now have resolution sections with commit hashes + version refs                       |
| 9  | **Annotated 2 HTML files** (brainstorm + brutal review) with HTML comment resolutions                          | Non-destructive, no visual change, CSP-safe                                                   |
| 10 | **Updated 7 planning doc statuses** from stale "ACTIVE"/"awaiting" to "Done"                                   | All planning docs now accurately reflect ship state                                           |

---

## b) PARTIALLY DONE

| # | Item                                 | What's done                                                                 | What's missing                                                                                                                                                                   |
| - | ------------------------------------ | --------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1 | **Historical file annotation sweep** | 23 of 49 files annotated (21 status/reviews/brainstorm + 2 HTML)            | **13 status files un-annotated** (domains-firebase, docs-health-audit, v0.31.0-dedup, July 26 dedup arc x5, v0.32.0 release, July 2 HTML x3, July 9 HTML, prior session report)  |
| 2 | **Planning doc annotations**         | 7 planning docs status-updated, 1 annotated with resolution                 | **4 planning docs** without resolution sections or stale-status (innovating-beyond-nom-execution-plan, comprehensive-improvement-plan, v0.30.0-decision-record, error-system-v2) |
| 3 | **Review annotations**               | 2 of 12 review files annotated (brutal-self-review Jul 5, brainstorm Jul 2) | **2 July review HTMLs** un-annotated (`2026-07-02_01-30_brutal-self-review.html`, `2026-07-02_07-30_brutal-self-review-daghtml.html`). June reviews are out of scope.            |
| 4 | **Git workflow**                     | Auto-git daemon committed 6 commits with the work                           | **NOT pushed.** No `git push` was run. 3 files remain uncommitted in working tree.                                                                                               |

---

## c) NOT STARTED

| # | Item                                                                                                                                                           |
| - | -------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1 | **Annotate 8 remaining July status files** — domains-firebase-hosting, docs-health-audit, v0.31.0-dedup, July 26 dedup arc (09:29, 09:48, 17:14, 17:26, 18:34) |
| 2 | **Annotate 4 remaining July HTML status files** — post-charmbracelet-x, dag-innovations, buildflow-breakage, type-aware-dedup-session                          |
| 3 | **Annotate 2 July review HTMLs** — brutal-self-review Jul 2 01:30, brutal-self-review-daghtml Jul 2 07:30                                                      |
| 4 | **Annotate 1 planning doc** — `2026-07-02_04-41_innovating-beyond-nom-execution-plan.md` (Tiers 2–4 shipped in v0.23.0)                                        |
| 5 | **`git push`** — 6 commits on master not pushed to origin                                                                                                      |
| 6 | **Commit the 3 remaining working-tree files** — planning doc, json-v2-migration status, public-presence status                                                 |
|   | ~~7~~                                                                                                                                                          |
