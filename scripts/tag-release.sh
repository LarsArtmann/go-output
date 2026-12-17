#!/usr/bin/env bash
# tag-release.sh — create a complete release tag family (root + 16 submodules).
#
# This script eliminates the recurring "missing submodule tags" failure mode
# by atomically creating all annotated tags on the same commit. It does NOT
# push by default — pass --push to publish (explicit user action).
#
# Usage: scripts/tag-release.sh <version> [--push]
#   version   e.g. v0.38.0 (must start with 'v')
#   --push    push the root tag ALONE first (fires release.yml, which then
#             creates and pushes the 16 submodule tags itself), then push
#             submodule tags in batches of ≤3 as a fallback — skipping tags
#             that already exist on origin (a duplicate annotated tag is
#             rejected by GitHub with exit 128).
#
# What it does (in order):
#   1. Fetch tags + verify remote state (avoid clobbering existing tags)
#   2. Verify working tree is clean
#   3. Verify the version does not already exist locally or on origin
#   4. Run pre-tag-check.sh (build + test + race + coverage + bench all modules)
#   5. Create 1 root + 16 submodule annotated tags on HEAD
#   6. Verify tag family parity (17 tags, all annotated, all on same commit)
#   7. With --push: root tag alone, then submodule batches ≤3
#
# What it does NOT do:
#   - Push without --push (safety: never push without explicit user action)
#   - Promote CHANGELOG (do that in a release-prepare commit first)
#   - Create GitHub Releases (release.yml handles that)
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
cd "$ROOT_DIR"

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[0;33m'
NC='\033[0m'

fail() {
	echo -e "${RED}FAIL:${NC} $*" >&2
	exit 1
}
info() { echo -e ":: $*"; }
pass() { echo -e "${GREEN}ok${NC}  $*"; }

# ---------------------------------------------------------------------------
# Submodules that get release tags (excludes test-only: examples, integration).
# Keep in sync with .github/workflows/release.yml TAGGED_SUBMODULES.
# ---------------------------------------------------------------------------
TAGGED_SUBMODULES=(
	bdd d2 daghtml delimited escape graph markdown markup
	nom plantuml serialization table testhelpers testhelpers/graphtest tree tui
)

# ---------------------------------------------------------------------------
# 0. Parse arguments
# ---------------------------------------------------------------------------
VERSION=""
PUSH=0
for arg in "$@"; do
	case "$arg" in
	--push) PUSH=1 ;;
	-*) fail "unknown option: $arg (supported: --push)" ;;
	*)
		if [ -n "$VERSION" ]; then
			fail "unexpected extra argument: $arg"
		fi
		VERSION="$arg"
		;;
	esac
done
if [ -z "$VERSION" ]; then
	fail "usage: scripts/tag-release.sh <version> [--push]  (e.g. v0.38.0)"
fi
case "$VERSION" in
v*) ;;
*) fail "version must start with 'v' (got: $VERSION)" ;;
esac

VER_NUM="${VERSION#v}"

info "tagging release $VERSION (root + ${#TAGGED_SUBMODULES[@]} submodules)"
echo

# ---------------------------------------------------------------------------
# 1. Fetch tags + verify remote state
# ---------------------------------------------------------------------------
info "fetching tags from origin"
git fetch --tags
pass "tags synced"

info "checking remote for existing $VERSION tags"
REMOTE_TAGS=$(git ls-remote --tags origin | grep -F "/$VERSION" || true)
if [ -n "$REMOTE_TAGS" ]; then
	echo "$REMOTE_TAGS"
	fail "$VERSION tags already exist on origin — use a new version or retract"
fi
pass "no $VERSION tags on origin"

# ---------------------------------------------------------------------------
# 2. Verify clean working tree
# ---------------------------------------------------------------------------
info "checking working tree"
if ! git diff-index --quiet HEAD --; then
	fail "working tree is dirty — commit or stash before tagging"
fi
pass "working tree is clean"

# ---------------------------------------------------------------------------
# 3. Verify version does not exist locally
# ---------------------------------------------------------------------------
if git rev-parse -q --verify "refs/tags/$VERSION" >/dev/null; then
	fail "root tag $VERSION already exists locally"
fi
for mod in "${TAGGED_SUBMODULES[@]}"; do
	SUBTAG="${mod}/${VERSION}"
	if git rev-parse -q --verify "refs/tags/${SUBTAG}" >/dev/null; then
		fail "submodule tag $SUBTAG already exists locally"
	fi
done
pass "no $VERSION tags exist locally"

# ---------------------------------------------------------------------------
# 4. Run pre-tag-check.sh (build + test + race)
# ---------------------------------------------------------------------------
info "running pre-tag checks (build + test + race all modules)"
bash "$SCRIPT_DIR/pre-tag-check.sh"
echo

# ---------------------------------------------------------------------------
# 5. Create root + submodule annotated tags
# ---------------------------------------------------------------------------
COMMIT=$(git rev-parse HEAD)
info "creating annotated tags on $COMMIT"

git tag -a "$VERSION" -m "$VERSION" "$COMMIT"
pass "created root $VERSION"

for mod in "${TAGGED_SUBMODULES[@]}"; do
	SUBTAG="${mod}/${VERSION}"
	git tag -a "$SUBTAG" -m "$VERSION" "$COMMIT"
	pass "created $SUBTAG"
done

# ---------------------------------------------------------------------------
# 6. Verify tag family parity
# ---------------------------------------------------------------------------
echo
info "verifying tag family ($((1 + ${#TAGGED_SUBMODULES[@]})) tags, all annotated, all on same commit)"

TAG_COUNT=$(git tag -l "*$VERSION" | wc -l)
EXPECTED=$((1 + ${#TAGGED_SUBMODULES[@]}))
if [ "$TAG_COUNT" -ne "$EXPECTED" ]; then
	fail "expected $EXPECTED tags, found $TAG_COUNT"
fi

NON_ANNOTATED=0
WRONG_COMMIT=0
for t in $(git tag -l "*$VERSION"); do
	[ "$(git cat-file -t "$t")" = "tag" ] || NON_ANNOTATED=$((NON_ANNOTATED + 1))
	[ "$(git rev-list -n1 "$t")" = "$COMMIT" ] || WRONG_COMMIT=$((WRONG_COMMIT + 1))
done

[ "$NON_ANNOTATED" -eq 0 ] || fail "$NON_ANNOTATED tag(s) are not annotated"
[ "$WRONG_COMMIT" -eq 0 ] || fail "$WRONG_COMMIT tag(s) point to wrong commit"

pass "all $EXPECTED tags annotated, all on $COMMIT"

# ---------------------------------------------------------------------------
# 7. Push (only with --push): root tag alone first, then submodule batches ≤3
# ---------------------------------------------------------------------------
# Order matters: GitHub creates NO tag events when a single push carries more
# than three tags, so one bulk push of the family would silently skip
# release.yml, the GitHub Release, and the website redeploy (v0.38.6 hit
# exactly that). The root tag ALONE fires release.yml — the workflow then
# creates and pushes the 16 submodule tags itself (and is idempotent about
# it, checked against origin). The local batches below are the fallback for
# the case where the workflow did not run; each tag is checked against
# origin first because pushing a duplicate annotated tag object is rejected
# with exit 128 (v0.38.0 hit that).
if [ "$PUSH" = "1" ]; then
	echo
	info "pushing $VERSION root tag alone (fires release.yml)"
	git push origin "refs/tags/$VERSION"
	pass "root tag $VERSION pushed"

	info "pushing submodule tags in batches of ≤3 (skipping tags already on origin)"
	BATCH=()
	push_batch() {
		local count=${#BATCH[@]}
		if [ "$count" -eq 0 ]; then
			return 0
		fi
		git push origin "${BATCH[@]}"
		pass "pushed batch: ${BATCH[*]}"
		BATCH=()
	}
	for mod in "${TAGGED_SUBMODULES[@]}"; do
		SUBTAG="${mod}/${VERSION}"
		if git ls-remote --exit-code --tags origin "refs/tags/${SUBTAG}" >/dev/null 2>&1; then
			info "skip ${SUBTAG} (already on origin — release.yml created it)"
			continue
		fi
		BATCH+=("refs/tags/${SUBTAG}")
		if [ "${#BATCH[@]}" -eq 3 ]; then
			push_batch
		fi
	done
	push_batch

	if command -v gh >/dev/null 2>&1; then
		info "waiting up to 30s for the release.yml run to start"
		RUN_STARTED=0
		for _ in 1 2 3 4 5 6; do
			sleep 5
			if gh run list --workflow release.yml --limit 3 --json status,headBranch \
				| grep -q "$VERSION"; then
				RUN_STARTED=1
				break
			fi
		done
		if [ "$RUN_STARTED" = "1" ]; then
			pass "release.yml is running — watch: gh run watch (release.yml)"
		else
			echo -e "${YELLOW}WARN:${NC} release.yml has not started after 30s. Check:
			 gh run list --workflow release.yml — if absent, the tag event did not
			 fire; push the submodule batches manually (they were pushed above) and
			 create the Release: gh release create $VERSION --generate-notes --latest"
		fi
	else
		echo -e "${YELLOW}WARN:${NC} gh not found — verify manually:
		 gh run list --workflow release.yml; confirm the GitHub Release and the
		 website redeploy exist before considering $VERSION published."
	fi
else
	echo
	echo "Tags are LOCAL only. To publish, either re-run with --push:"
echo
echo -e "${GREEN}========================================================${NC}"
echo -e "${GREEN}  $VERSION tag family created ($EXPECTED tags)${NC}"
echo -e "${GREEN}========================================================${NC}"
echo
echo "Tags are LOCAL only. To publish:"
echo "  1. git push origin master"
echo "  2. git push origin $VERSION"
echo "     (the root tag ALONE — this is what fires release.yml, which then creates"
echo "      and pushes the 16 submodule tags and the GitHub Release)"
echo "  3. git push origin refs/tags/*$VERSION   # only if release.yml did not run"
echo
echo "Never push all $EXPECTED tags in one push: GitHub creates NO tag events when a"
echo "single push contains more than three tags, so release.yml, the GitHub Release,"
echo "and the website redeploy would silently never run (v0.38.6 hit this)."
echo
echo "Or let the auto-git daemon push them."
