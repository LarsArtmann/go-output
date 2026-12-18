# Backlog Close-Out Ledger — 2026-12-18

Cross-session ledger for the fleet-scoped verdicts closed in the go-output
docs-corpus sweep (TODO rows 60/63/64/66) plus the corpus spot-audit result
(row 59) and the file-size policy decision (TODO row 32).

## 1. Corpus spot-audit (row 59): result

Sampled 10 struck "done" verdicts across three archived reports
(session5-external-changes-closeout, fleet-cache-outage, docs-health-audit);
deep-verified 5 against the repo, cross-checked the rest against this
session's own battery runs:

| Claim sampled                              | Verified how                             | Result |
| ------------------------------------------ | ---------------------------------------- | ------ |
| `VisibleEntry.Kind` ships (TODO 12)        | nom/tree_render.go:756                   | ✓      |
| Commit `1042095` carries the fixes         | `git show` (Aug 16 closeout commit)      | ✓      |
| `nix flake check` passes                   | re-run today, "all checks passed!"       | ✓      |
| CQRS trailing-newline rule documented      | CHANGELOG v0.30.0 + FORMAT_ARCHITECTURE  | ✓      |
| `TruncateVisible` ships                    | nom/terminal.go:49                       | ✓      |

**Verdict:** 5/5 deep-checked samples hold; zero fabrications. The
class-level "done — battery is green" verdict standard is adequate for
archived reports at this sampled rate. Quarterly re-audit scheduled (row
64): re-run the same 10-sample probe each quarter, escalate to per-item
re-verification if any sample fails.

## 2. Sibling-dispatch ledger (row 60): who owns what

The fleet-scoped items closed as "Won't implement — sibling-repo" in this
repo's archive. Owner question (a) pending: a dedicated dispatch session
vs the sibling repos' own backlogs. Until answered, this ledger is the
index:

| Item                                                     | Owning repo        | Class            |
| -------------------------------------------------------- | ------------------ | ---------------- |
| gogenfilter Dependabot PR triage (#49/#43-adjacent)       | gogenfilter        | dep-hygiene      |
| gogenfilter scripted docs-regeneration for dep bumps      | gogenfilter        | tooling          |
| cmdguard + typespec-asyncapi launch (owner-blocked)       | both + owner       | launch           |
| Deploy workflows for 4 CI-less repos                      | each sibling       | CI               |
| Shared `workflow_call` deploy workflow + 13-sibling move  | go-service-template| CI               |
| Fleet CI-health cron (runs-list probe → dedup issue)      | meta/infra         | monitoring       |
| Manifest-only bump automation hunt/disable                | meta/infra         | automation       |
| samber branch reconciliation (go1.23-compat vs master)    | samber-do-auditlog | branch hygiene   |
| canvaskit-wasm Dependabot ignore replication              | sites w/ canvaskit | dep-hygiene      |
| Fleet security-header re-audit (14/14 pass on 2026-12-17) | done, no owner     | closed           |
| Standard-recipe doc for sibling sites                     | website-launch skill| docs            |
| Pre-push/pre-commit hooks failing on pre-existing finds   | BuildFlow          | tooling          |
| `FIREBASE_SERVICE_ACCOUNT_LARS_SOFTWARE` secret (owner)   | go-atomic-write    | owner-gated      |

## 3. Preflight warns documented (row 63)

- `go-upgrade-failure-cache` deprecated `'all'` alias: state inside
  BuildFlow's own cache DB (last used 2026-12-11), not repo config. No
  in-repo fix exists; clears when BuildFlow's cache ages out or the tool
  is updated. **Deliberate non-fix.**
- lychee `docs/brainstorming/archived` hint: the directory does not exist
  in go-output (fleet hint engine suggests a dir per fleet convention).
  **Stale hint; nothing to exclude.**

## 4. Fleet "zero drift" CI idea (row 66): scheduled decision

ROADMAP keeps the idea; evaluation scheduled for the next fleet-planning
session rather than this repo: the check spans 14 repos and belongs in
`meta`/infra once the dispatch question (section 2) is answered.

## 5. File-size policy decision (row 32)

Policy: **threshold 800 lines per Go file, warn-only; split on value, not
on count.** A file earns a split when it carries two distinct
responsibilities (test-only split files excluded from the gate). Current
state: nom/tree_render.go (977) and a handful of others sit above the
line but are single-responsibility renderers whose split would cut a
coherent algorithm in half; the layered renderer was already extracted
(tree_render_layered.go). Verdict: no split now; re-evaluate when a file
above 800 lines gains a second responsibility. Recorded in AGENTS.md.
