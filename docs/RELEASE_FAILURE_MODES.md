# Release Failure Modes

Companion to `RELEASE_CHECKLIST.md`. Every entry here is a failure this repo has
actually hit, with the evidence that proved it and the command that recovers it.
Read this before a tag push and after any red Release run.

Last verified: 2026-12-19 (v0.39.1 release, the first `Release` run green end to end on
a fresh tag push); mode 8 added 2026-12-18 (v0.39.0), modes 9 and 10 added
2026-12-19 (v0.39.1).

## The one-line summary

**A green `Release` run is not the same as a published release.** For v0.36.0,
v0.37.0, v0.38.0, v0.38.5, v0.38.6, and v0.38.7 every build/test/lint/benchmark
step passed, and multiple of them still produced no GitHub Release and no website
redeploy. A green run can also skip a job: v0.39.1's website redeploy was
`skipped` (mode 9). Always assert the artifacts, not the run colour.

## Failure modes

| #  | Mode                                                | Symptom                                                                                                                                                                                                                                                                                                          | Evidence (2026-10-19/20)                                                                                                                                                                                                                                                                                                                                                           |
| -- | --------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1  | **>3 tags in one push**                             | No `Release` run is created at all; nothing fails either — the workflow simply never starts.                                                                                                                                                                                                                     | v0.38.6: pushing `refs/tags/*v0.38.6` produced zero runs. GitHub: "Events will not be created for tags when more than three tags are pushed at once".                                                                                                                                                                                                                              |
| 2  | **No git identity on the runner**                   | `Create and push submodule tags` fails with `fatal: empty ident name (…not allowed)`, exit 128.                                                                                                                                                                                                                  | v0.38.7 run `39328156656`. Same step failed for every earlier tag (15 s–4 min runs). Fixed in `#59cd988`.                                                                                                                                                                                                                                                                          |
| 3  | **Duplicate annotated tag object**                  | `git push` of a submodule tag is rejected (exit 128) when origin already has that tag with a different object hash.                                                                                                                                                                                              | v0.36.0/v0.37.0 era. The step now skips tags that exist on origin.                                                                                                                                                                                                                                                                                                                 |
| 4  | **Frozen workflow file at the tag**                 | A workflow fix cannot repair an existing tag: the tagged commit's workflow is what runs. Re-running a failed tag job re-runs the same broken file.                                                                                                                                                               | v0.38.7 rerun failed identically.                                                                                                                                                                                                                                                                                                                                                  |
| 5  | **CI-only gate red at the tag**                     | A gate that exists only in CI (e.g. the 80% coverage threshold) can fail a tag's check permanently.                                                                                                                                                                                                              | v0.38.6 tagged at `daghtml` 77.2%; the fix landed after (`#c3a9094`), so only `v0.38.7` shows green.                                                                                                                                                                                                                                                                               |
| 6  | **Website blocked independently of the Go release** | `Website`/`Build Website` fails while the Go release is fine (e.g. `astro check` rejects `typescript@7`, or `pnpm install --frozen-lockfile` fails because the manifest was bumped without re-locking).                                                                                                          | v0.38.6/7: TS 7 rejection; BuildFlow `pnpm-update` manifest bump.                                                                                                                                                                                                                                                                                                                  |
| 7  | **Transient network failure mid-run**               | A module zip download fails (`stream error: … INTERNAL_ERROR`), failing the build step.                                                                                                                                                                                                                          | v0.38.7 first attempt, `charmbracelet/x/exp/teatest/v2`.                                                                                                                                                                                                                                                                                                                           |
| 8  | **Stale sibling pins at the tag**                   | Every in-repo check and the whole `Release` run are green, yet `go get github.com/larsartmann/go-output/<module>@vX.Y.Z` fails in a consumer: `undefined: output.<NewAPI>` for a sub-module compiled against the previous root, or `invalid version: unknown revision 000000000000` when a sentinel pin shipped. | v0.39.0 (2026-12-18, tag commit `2dcd8e9`): every pin still at v0.38.7, two sentinels in `d2`; `scripts/verify-consumer-build.sh v0.39.0` reports 4 of 17 modules that do not work for a consumer (`d2`, `markdown`, `table`, `tui`) and 9 more that compile but publish the v0.38.7 pins. The `replace` directives hide the pins inside the clone, so nothing in-repo can see it. |
| 9  | **Release's website redeploy skipped**              | `release.yml` is green and the Release exists, but its `Redeploy Website / Deploy Website` job shows `skipped`, so the site was not redeployed from the tag.                                                                                                                                                     | v0.39.1 run `50491122543` (2026-12-19): inside the called `website.yml` the event is the caller's `push` and the ref is the tag, which the deploy `if` did not admit. Fixed after the tag (`startsWith(github.ref, 'refs/tags/v')`); not yet exercised by a real tag.                                                                                                              |
| 10 | **Pin gates blind to a module name**                | `bump-sibling-pins.sh` reports a file as pinned and the `pre-tag-check.sh` gate passes while a `go.mod` still pins a sibling at the previous version.                                                                                                                                                            | v0.39.1 (2026-12-19): the pattern's module class `[a-z/-]` had no digit, so the `d2` pins in `examples/go.mod` and `integration/go.mod` were never bumped or checked; both modules are unpublished, so no consumer hit it. The pattern lives in `scripts/lib/sibling-pins.sh` and every script self-tests it first.                                                                |

## Publish order (avoids mode 1 by construction)

```bash
git push origin master        # ordinary commits first
git push origin vX.Y.Z        # ROOT TAG ALONE — this is the event that fires release.yml
```

`release.yml` then creates and pushes the 16 submodule tags (mode 2 is fixed) and
creates the GitHub Release. Push the submodule tags by hand only if that step did
not run:

```bash
git push origin 'refs/tags/*vX.Y.Z'   # many tags at once is fine here — no workflow needs those events
```

## Recovery procedures

| Missing artifact                 | Command                                                                                                                                                                                                               |
| -------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| GitHub Release                   | `gh release create vX.Y.Z --generate-notes --latest`                                                                                                                                                                  |
| Submodule tags                   | `git push origin 'refs/tags/*vX.Y.Z'` from a clone that has the family (`scripts/tag-release.sh` creates it)                                                                                                          |
| Website redeploy                 | `gh workflow run website.yml --ref vX.Y.Z` (use `--ref master` if the tag's tree is itself broken; also the recovery when the Release run's deploy job was skipped, mode 9)                                           |
| Transient failure                | `gh run rerun <run-id> --failed`                                                                                                                                                                                      |
| A red check on a tag             | Nothing — cut the next patch release (mode 4/5). Do **not** plan to re-tag.                                                                                                                                           |
| Broken consumer modules (mode 8) | Cut the next patch release with `scripts/bump-sibling-pins.sh vX.Y.(Z+1)` run BEFORE tagging (checklist step 2b). Until it ships, consumers require the root module and every used sub-module at `vX.Y.Z` explicitly. |

## Post-release assertions (run these, do not assume)

```bash
VERSION=v0.39.1
git ls-remote --tags origin | grep -c "$VERSION"   # expect 34 (17 tags + 17 peeled)
gh release view "$VERSION" --json tagName --jq .tagName
gh run list --workflow=release.yml --limit 3        # inspect the CONCLUSION, not the step list
gh run view <release-run-id> --json jobs --jq '.jobs[] | "\(.name): \(.conclusion)"'  # no `skipped` on Redeploy Website / Deploy Website (mode 9)
gh workflow run website.yml --ref "$VERSION"        # then confirm Build + Deploy both succeed
go list -m -versions github.com/larsartmann/go-output/daghtml | tr ' ' '\n' | grep -qx "$VERSION"  # proxy serves it
scripts/verify-consumer-build.sh "$VERSION"        # a scratch consumer can go get + compile every module (mode 8)
```

Any missing item means the release is not published, regardless of how the
`Release` run looks.

## History

- v0.36.0, v0.37.0, v0.38.0, v0.38.5, v0.38.6, v0.38.7 — Releases created
  manually or not at all because the tag step failed (modes 2/3). This is why the
  checklist's step 8 exists and why the workflow now sets a git identity and runs
  the Release before the tags.
- v0.38.6 — the newest tag showed a red `Build & Test` check (mode 5) until
  v0.38.7 superseded it.
- v0.39.0 — tagged with every sibling pin still at v0.38.7 and two sentinels
  in `d2`; `d2`, `markdown`, `table` and `tui` did not work for consumers
  (mode 8) until v0.39.1 cut with the pins bumped before tagging.
- v0.39.1 (2026-12-19) — the first `Release` run that completed on a fresh tag
  push: pins bumped and committed before the tag, root tag pushed alone,
  `verify-consumer-build.sh` green for all 17 modules. Its website redeploy job
  was skipped (mode 9); the manual dispatch redeployed the site. Two `d2`
  pins in the unpublished `examples` and `integration` modules were missed
  by the bump and by the gate (mode 10); an automated repair sweep fixed them.
