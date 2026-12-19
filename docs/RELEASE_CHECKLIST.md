# Release Checklist

The authoritative 8-step sequence for cutting a release. Every step is
mandatory. Skipping any step has caused broken releases in the past
(v0.36.0 and v0.37.0 both shipped without submodule tags; v0.39.0 shipped
with every sub-module still pinning the previous root version, which broke
`go get` for external consumers).

## Tag Convention

- **17 tags per release**: 1 root (`vX.Y.Z`) + 16 submodule tags (`<module>/vX.Y.Z`).
- **All annotated** (never lightweight — `git cat-file -t <tag>` must return `tag`).
- **All on the same commit**.
- **Excluded from tagging**: `examples/` and `integration/` (test-only modules).
- **Tag message**: `vX.Y.Z` (or `vX.Y.Z: <summary>` for manual tags).

### The 16 Tagged Submodules

```
bdd  d2  daghtml  delimited  escape  graph  markdown  markup
nom  plantuml  serialization  table  testhelpers  testhelpers/graphtest  tree  tui
```

## The 8-Step Sequence

### 1. Promote CHANGELOG

Move entries from `[Unreleased]` to `[X.Y.Z] - YYYY-MM-DD` in `CHANGELOG.md`.

```bash
# Verify the version isn't already in the CHANGELOG
grep -c "\[X.Y.Z\]" CHANGELOG.md  # should be 0 before, 1 after
```

### 2. Create release-prepare commit

```bash
git add CHANGELOG.md
git commit -m "chore(release): prepare vX.Y.Z changelog"
```

### 2b. Pin every sibling module to the new version (BEFORE tagging)

Every module's `go.mod` must pin the NEW version for all
`github.com/larsartmann/go-output/*` requires (Pattern B, ADR 009
amendment). The pins point at the PREVIOUS release until this step runs.

The order is load-bearing. Inside the clone the pins are invisible (the
`replace` directives always win), but they are what an external consumer
resolves. v0.39.0 was tagged with every sub-module still pinning root
v0.38.7, so `go get github.com/larsartmann/go-output/markdown@v0.39.0` failed
to compile with `undefined: output.Alignment` in every consumer that did not
pin the root module itself.

```bash
scripts/bump-sibling-pins.sh vX.Y.Z   # go get <sibling>@vX.Y.Z in every module
nix run .#tidy                        # must preserve the pins — if any go.mod reverts, investigate
nix run .#build && nix run .#test
git add -A && git commit -m "chore(deps): pin sibling modules to vX.Y.Z"
```

The version does not have to exist yet: each sibling is replaced by a local
directory, so `go get` only rewrites the pin. `scripts/pre-tag-check.sh`
refuses to tag while any pin differs from the release version. A
`v0.0.0-00010101…` sentinel anywhere is a release blocker.

### 3. Verify CI is green

Check the latest CI run on the release-prepare commit's branch.
Do NOT proceed if CI is red.

### 4. Run pre-tag checks

```bash
nix run .#setup-workspace   # ensure go.work exists
scripts/pre-tag-check.sh vX.Y.Z
```

This verifies the working tree is clean, CI is green on the exact commit, and
every sibling pin already equals `vX.Y.Z` (step 2b ran), then builds,
tests, and race-tests all 19 modules.

### 5. Create the tag family

**Option A — automated (recommended):**

```bash
scripts/tag-release.sh vX.Y.Z
```

This runs the full sequence: fetch, verify clean tree, pre-tag-check, tag
root + 16 submodules, verify parity.

**Option B — manual (if you must):**

```bash
git fetch --tags
git ls-remote --tags origin | grep vX.Y.Z  # must be empty

COMMIT=$(git rev-parse HEAD)
MSG="vX.Y.Z: <summary from CHANGELOG>"

# Root tag
git tag -a vX.Y.Z -m "$MSG" "$COMMIT"

# 16 submodule tags
for mod in bdd d2 daghtml delimited escape graph markdown markup \
           nom plantuml serialization table testhelpers testhelpers/graphtest tree tui; do
  git tag -a "${mod}/vX.Y.Z" -m "$MSG" "$COMMIT"
done
```

### 6. Push tags

```bash
git push origin vX.Y.Z                 # FIRST, ALONE — this is the event that fires release.yml
git push origin "refs/tags/*vX.Y.Z"    # then the rest (their events are irrelevant)
```

**The two pushes are not interchangeable.** GitHub creates no tag events when a
single push contains more than three tags, so pushing only the wildcard (or
letting the auto-git daemon push the whole family at once) silently skips
`release.yml`: no submodule tags, no GitHub Release, no website redeploy. v0.38.6
lost its Release exactly this way.

The `release.yml` workflow triggers on the root `v*` tag, runs
build/test/lint/govulncheck/benchmarks, **creates the GitHub Release**, and then
auto-creates any missing submodule tags as a safety net.

### 7. Verify GitHub Release

- Go to the repository Releases page.
- Confirm a release for `vX.Y.Z` exists. Its generated body is only a compare
  link (the commits are auto-commits), so replace it with the release's
  CHANGELOG section: `gh release edit vX.Y.Z --notes-file <file>`.
- Confirm the release run's `Redeploy Website / Deploy Website` job is
  `success`, not `skipped` (`gh run view <run-id> --json jobs`). A skipped job
  means the live site was not redeployed from the tag; redeploy it by hand
  with `gh workflow run website.yml --ref vX.Y.Z` (RELEASE_FAILURE_MODES
  mode 9).
- If missing, the `release.yml` step failed — check the Actions tab, then follow
  `RELEASE_FAILURE_MODES.md` (recovery is a `gh release create`, never a re-tag).

### 8. Verify the release works for an external consumer

```bash
scripts/verify-consumer-build.sh vX.Y.Z
```

For the root module and every tagged sub-module it runs `go get` for the
module at `vX.Y.Z` inside a scratch consumer, compiles it, and checks that the published
`go.mod` pins every sibling at `vX.Y.Z`. It needs network access to the module
proxy; in-repo checks cannot cover this because the `replace` directives hide
the pins inside the clone. A red result after the tags are pushed means a
patch release; until it ships, consumers pin the root module and every
sub-module they use at `vX.Y.Z` explicitly.

## Post-Release Verification

```bash
# Verify all 17 tags exist on origin, annotated, on same commit
git fetch --tags
git tag -l '*vX.Y.Z' | wc -l   # must be 17
for t in $(git tag -l '*vX.Y.Z'); do
  echo "$(git cat-file -t $t) $(git rev-list -n1 $t | cut -c1-7) $t"
done
```

All must show `tag` (annotated) and the same commit SHA.

## What To Do If Something Goes Wrong

### Missing submodule tags (the recurring failure)

If the root tag was pushed but submodule tags are missing:

```bash
git fetch --tags
COMMIT=$(git rev-list -n1 vX.Y.Z)
MSG="vX.Y.Z: <summary>"

for mod in bdd d2 daghtml delimited escape graph markdown markup \
           nom plantuml serialization table testhelpers testhelpers/graphtest tree tui; do
  SUBTAG="${mod}/vX.Y.Z"
  if ! git rev-parse -q --verify "refs/tags/${SUBTAG}" >/dev/null; then
    git tag -a "$SUBTAG" -m "$MSG" "$COMMIT"
    echo "created $SUBTAG"
  fi
done
git push origin "refs/tags/*vX.Y.Z"
```

### Root tag is lightweight instead of annotated

```bash
COMMIT=$(git rev-list -n1 vX.Y.Z)
git tag -d vX.Y.Z
git tag -a vX.Y.Z -m "vX.Y.Z: <summary>" "$COMMIT"
git push --force-with-lease origin vX.Y.Z
```

This changes only the tag metadata (commit is unchanged). The Go module
proxy resolves tags to commits, so module content is unaffected.

### Sub-modules still pin the previous release (v0.39.0)

Symptom: `go get github.com/larsartmann/go-output/<module>@vX.Y.Z` compiles
inside the clone but fails for a consumer (`undefined: output.<NewAPI>`), or
`scripts/verify-consumer-build.sh vX.Y.Z` reports stale sibling pins.

Cause: the release was tagged before step 2b ran, so the published sub-module
`go.mod` files still require the previous root version.

Recovery: tags are immutable on the module proxy, so the fix is a patch
release. Run `scripts/bump-sibling-pins.sh vX.Y.(Z+1)` first, then steps 3-8.
Workaround for consumers until it ships:

```bash
go get github.com/larsartmann/go-output@vX.Y.Z github.com/larsartmann/go-output/<module>@vX.Y.Z
```

### Retracting a bad release

Add to root `go.mod`:

```
retract vX.Y.Z
```

Then cut a new version (vX.Y.(Z+1)) that supersedes it. Document the
retraction in the CHANGELOG.

## See Also

- `RELEASE_FAILURE_MODES.md` — every way a tag push has silently produced no
  Release (the >3-tags push rule, the runner git-identity bug, frozen workflow
  files, CI-only gates, stale sibling pins) with the exact recovery command
  for each.
