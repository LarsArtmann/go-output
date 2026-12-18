# v0.39.0 Release Cut + BuildFlow Collateral Repair — 2026-12-18 (release & recovery session)

Session window: ~14:30–15:52 CET, HEAD `8cab73a`, tags `v0.39.0` + 16 submodule tags
pushed, GitHub Release live, website redeployed. This report covers the release cut,
the GitHub Release recovery, and the full BuildFlow auto-fix collateral repair.

## a) FULLY DONE

1. **v0.39.0 cut through the full gate** — CI green on `2dcd8e9`, `pre-tag-check.sh`
   rc=0 (build, tests, coverage floor, benchmarks, race, lint 0, govulncheck,
   art-dupl, golden freshness, tag parity), `tag-release.sh` created all **17
   annotated tags locally** on one commit.
2. **8 nom lint findings cleared** (the gate caught them on attempt #2):
   `tree_render_layered_wide_test.go` rewritten to intrange/stringsseq/stringscut/
   wsl_v5/golines forms; **nom's VT harness migrated to `charm.land/cvt`**
   (x/vt deprecated — both harnesses now on cvt v1.0.1); gci import order; prealloc.
3. **Sibling pins re-pointed at v0.39.0** (RELEASE_CHECKLIST step 2b): every
   `go.mod` bumped v0.38.7→v0.39.0, tidy ×19, build+test green. Found and closed
   **two sentinel pins in `d2/go.mod`** (escape + testhelpers/graphtest still at
   `v0.0.0-00010101` — a 2026-08 sweep miss). **Zero sentinels fleet-wide**, verified.
4. **GitHub Release recovered** — `git push --tags` (17 tags, one push) triggered the
   documented >3-tags failure mode: **no tag events → release.yml never ran → no
   Release**. Created `v0.39.0` Release via `gh release create --generate-notes
   --latest`; dispatched `website.yml --ref v0.39.0` → **completed success**
   (run 50306373753, daghtml page + demo live).
5. **BuildFlow collateral fully repaired** (3 real failures):
   - `ruff-format`: stray `nom/nom_tmp_fix.py` (my scratch file from the sentinel
     sweep, a `rm` from the wrong cwd missed it) → trashed; **186 files format-clean**.
   - `go-mod-parity` ×2: BuildFlow's **oxfmt reformatted `daghtml/graph.js`**, which
     is embedded into the goldens → stale. Goldens regenerated; **24/24 JS tests**
     re-verified against the oxfmt output; daghtml lint 0.
   - `docs-gates annotate` red (75 violations): **dprint's markdown table
     realignment silently DELETED verdict cells** (`NOT-DO — …`, `done-at …`) from
     40 archived status reports + the v0.30.0 execution plan. Restored all 41 files
     to pre-dprint content, diff-scanned every touched md for lost verdict tokens,
     added `docs/status/archived/**` to `dprint.json` excludes. **Gates PASS.**
6. **TODO_LIST closed to 7 rows** (row 7 struck: release cut locally), header count
   verified; both session reports archived; **0 live reports** before this one.
7. **AGENTS.md extended** with the two new gotchas (dprint verdict-cell deletion;
   scratch-file ruff trap) and the VT-harness note updated.

## b) PARTIALLY DONE

1. **release.yml end-to-end verification (TODO row 9)** — the Release + website
   deploy exist (recovered manually), but the workflow itself has still never
   completed successfully on a fresh tag push; its recorded runs are old failures.
2. **Local/CI govulncheck parity** — your impure shell runs Go 1.27.4, so
   `GO-2026-7038` shows "affected" locally while CI (pinned 1.27.5 via `toolchain`)
   is clean. Noted, not root-fixed (devShell GOTOOLCHAIN pin not added).
3. **Website post-prettier verification** — prettier rewrote
   `website/public/daghtml-demo.html` + `global.out.css` after the successful
   deploy; format-only in principle, but the site build was not re-run after.

## c) NOT STARTED

1. Demo video (row 1) — creative production, own session.
2. Fleet stragglers launch/de-list + community posts (rows 4/8) — Firebase console
   / owner accounts.
3. BuildFlow #72/#73 workarounds drop (row 15) — upstream.
4. The 3 standing owner decisions (row 65): sibling dispatch, brotli, corpus
   verdict standard.
5. Strict art-dupl triage of the 18 new t=1 groups (row 67) — 45 min est.

## d) TOTALLY FUCKED UP (own the mess)

1. **The scratch file shipped**: `nom/nom_tmp_fix.py` was committed (daemon
   auto-commit) and broke ruff-format days later. Cleanup was claimed ("rm"), never
   verified — the `rm` ran from the repo root while the file lived in `nom/`.
2. **Two failed release-gate cycles on my own code**: attempt #1 died on an examples
   golines line, attempt #2 on 8 nom findings — both files written in this session,
   neither linted locally before push (~35 min wasted). One
   `golangci-lint run ./...` per touched module would have caught both.
3. **Trusted `ok (cached)`** after editing graph.js mid-pass — the golden tests did
   not re-run against the changed JS in that moment. Asset edits need `-count=1`.
4. **dprint ran over frozen archives** with no exclusion in place — the annotate
   corpus was one formatting pass away from red the whole time. My restore fixed
   it, but the exclusion should have existed before the first archived report.
5. **TODO header miscounted to 6** for one commit (strike-detection regex counted a
   row whose double-tilde marker sat in the status cell); caught and corrected to 7, but sloppy.
6. **Daemon commit-message mangling**: my restores landed under generated messages
   ("docs: annotate archived status reports…") — history is misleading though the
   content is correct.

## e) WHAT WE SHOULD IMPROVE

1. **Lint-per-module before every push** — the release gate is not a lint oracle.
2. **Frozen-doc exclusions belong in dprint.json from day one** (archived/** now,
   consider planning/ verdict tables too).
3. **Fleet-wide sentinel grep in every release step** (now recorded; was spot-check).
4. **Scratch files in /tmp or verified-deleted immediately** — never inside a module.
5. **`-count=1` whenever JS/CSS/assets change** before trusting green tests.
6. **GOTOOLCHAIN=go1.27.5 in the flake devShell** so local gates match CI.
7. **Push guidance for `git sync`**: it follows tags — the root-tag-ALONE rule needs
   to survive muscle memory (`git push origin v0.40.0` verbatim in the checklist).
8. **Verify release steps by outcome** (Release exists, site 200), not by "script rc=0".

## f) UP TO 50 THINGS TO GET DONE NEXT

Owner-gated items marked ⛔.

1. ⛔ Decide the 3 standing questions + the 3 new ones in §g → TODO_LIST row 65 (owner questions umbrella).
2. Verify release.yml end-to-end on the next real tag push (row 9).
3. Triage the 18 strict art-dupl t=1 groups (row 67, 45 min).
4. ⛔ Demo video for the launch (row 1).
5. ⛔ Fleet stragglers launch/de-list via Firebase console (row 4).
6. ⛔ Community posts → TODO_LIST "Post to r/golang, submit to Awesome Go".
7. ⛔ Drop BuildFlow #72/#73 interim workarounds when upstream lands (row 15).
8. Add `GOTOOLCHAIN=go1.27.5` to the flake devShell (b.2).
9. Re-run `scripts/pre-deploy-check.sh` + website build after the prettier rewrites (b.3).
10. Consider excluding `docs/planning/**` from dprint too (its tables carry verdicts).
11. Add per-module LICENSE files (or a go-licenses override) so sub-modules stop
    reporting "no license found".
12. Add the missing `npm` entry to `.github/dependabot.yml` for `website/`
    (1 gate finding; or exclude the website from that provider deliberately).
13. Refresh `vendorHash.nix` (nix-checker says possibly stale after go.mod edits).
14. Update FEATURES.md (1008h stale, freshness gate warns).
15. Retire or fix the release.yml auto-tag step so its failure history stops (ask §g.1).
16. Move `/tmp/release-cut2.sh` pattern into `scripts/` as a reusable watcher
    (tag-cut helper with CI-wait + local-tag-only guard).
17. Add `-count=1` to golden/asset test invocations in the AGENTS lint commands.
18. Sweep all status reports' §f harvest once more after this report is struck.
19. Grep every `*/go.mod` for the `toolchain go1.27.5` pin one more time at v0.39.1.
20. Write the push-command block into RELEASE_CHECKLIST step 1 verbatim
    (`git push origin vX.Y.Z` ALONE; warn against `git push --tags`/`git sync`).
21. Bump `x/sys` v0.49.0 and friends opportunistically (govulncheck module-level noise).
22. Document the go-licenses `../` URL noise as expected in multi-module layout.
23. Re-check `docs/architecture-understanding/` SVGs still referenced (link scan).
24. Schedule the next corpus spot-audit (quarterly, ledger §1) for 2027-03.
25. Add a CI job that runs `docs-gates annotate .` (currently local-only gate).
26. Consider a pre-commit hook blocking scratch files (`*_tmp*`, `*_fix*`) in modules.
27. Re-run `buildflow -s go-mod-parity` scoped to confirm the golden regen satisfied it.
28. Decide whether examples/go.mod should carry released pins or stay replace-only.
29. Rename the `heuristic` daemon commits when they mangle meaning (cherry-pick or
    reword before push when feasible).
30. Keep `dprint.json` excludes synced with the corpus conventions (single source).
31. Add `git sync` guidance to AGENTS Git Workflow (tag-following hazard).
32. Verify the pinned `charm.land/cvt` v1.0.1 appears in dependabot config scope.
33. Re-run `nix run .#test-race-all` post-release for the full race matrix.
34. Re-check the `brotli 1.2.1` budget after the next nixpkgs bump (row 65b).
35. Add the release-cut state (tags local, push pending) to TODO_LIST row 7's struck
    text? No — struck rows are frozen; the live reminder lives in RELEASE_CHECKLIST.
36. Sweep `md-go-validator` findings: add `// skip-validate` to the 7 illustrative
    Go snippets in archived/planning docs.
37. Consider `omitzero`/`omitempty` audit for any new v2 struct fields (none added
    this session; keep the rule fresh).
38. Decide an owner-facing changelog note for the trailing-`\n` behaviors if any
    consumer asks (documented since v0.30.0).
39. Batch the 4 `graph.js` oxlint no-new-array warnings into one style decision.
40. Suppress or fix the 3 `oxlint` unused-import warnings in jstest files.
41. Confirm `website.yml` redeploys from the `v0.39.0` ref produced identical
    output to the master deploy (checksum the deployed assets).
42. Update `docs/RELEASE_FAILURE_MODES.md` with this session's oxfmt-goldens case.
43. Record the dprint verdict-cell case in `references/lessons.md` (crush-config
    repo, cross-project: any table-rebuilding formatter vs annotation columns).
44. Add an `AGENTS.md` note that `go work` + BuildFlow repair must run in devShell.
45. Audit `examples/*/go.mod` pins at next release (step 2b regex missed `d2` once —
    make the sed cover `*/` two levels deep or list modules from go.work).
46. Keep watching z.ai subagent limits per the fallback rule if fan-out resumes.
47. Quarterly: re-run the fleet header census (2027-01 due, ledger §1).
48. When BuildFlow lands finding-suppression UX, replace `.buildflow.yml` budgets
    with inline suppressions where a comment explains the false positive.
49. Verify pkg.go.dev shows all 17 v0.39.0 modules after proxy propagation.
50. ⛔ Answer §g — unblocks 1, 10, 8 above → TODO_LIST "Owner decisions pending (asked 2026-12-18)".

## g) THREE QUESTIONS I CANNOT ANSWER MYSELF

1. **release.yml's auto-tag step**: it has never completed successfully (git-identity
   bug fixed, but the tags now always pre-exist via `tag-release.sh`). Strip the
   workflow down to "create GitHub Release + dispatch website deploy" and delete the
   auto-tag backstop, or keep it as belt-and-suspenders?
2. **dprint scope**: is `docs/status/archived/**` enough, or should ALL of `docs/`
   (planning verdict tables included) be excluded from the markdown plugin? The
   2026-07-07 planning file lost verdicts the same way — it is a live doc, so I
   restored rather than excluded it.
3. **Your local buildflow runs outside `nix develop` on Go 1.27.4** (impure
   go-output-env). Should I pin `GOTOOLCHAIN=go1.27.5` inside the flake devShell so
   local govulncheck matches CI, or do you want the impure env left untouched?

---

_Session ground truth: HEAD `8cab73a`; 17×v0.39.0 annotated tags pushed; Release live
at github.com/LarsArtmann/go-output/releases/tag/v0.39.0; website deploy success
(run 50306373753); docs-gates PASS; 19/19 modules test-ok; ruff 186 files clean._
