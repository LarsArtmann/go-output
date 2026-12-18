#!/usr/bin/env bash
# Pre-tag verification: run before cutting any release tag.
# Exits non-zero if any check fails. Run from the repo root (where go.work lives).
#
# Usage: scripts/pre-tag-check.sh [vX.Y.Z]
#   If a version is passed, the script also verifies the working tree is clean
#   and that the version tag does not already exist.
set -euo pipefail
export GOEXPERIMENT=jsonv2
# Pin the exact toolchain CI ships (ci.yml/release.yml GOTOOLCHAIN) so the
# gate tests what the release will run — the devshell's go_1_27 lags the
# stdlib security patches (GO-2026-7038 fixed only in go1.27.5).
export GOTOOLCHAIN=go1.27.5

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
cd "$ROOT_DIR"

VERSION="${1:-}"
RED='\033[0;31m'
GREEN='\033[0;32m'
NC='\033[0m'

fail() {
	echo -e "${RED}FAIL:${NC} $*" >&2
	exit 1
}
info() { echo -e ":: $*"; }
pass() { echo -e "${GREEN}ok${NC}  $*"; }

# ---------------------------------------------------------------------------
# Pre-flight: clean tree + tag-not-present (only when a version is supplied)
# ---------------------------------------------------------------------------
if [ -n "$VERSION" ]; then
	info "validating preconditions for $VERSION"

	if ! git diff-index --quiet HEAD --; then
		fail "working tree is dirty — commit or stash before tagging"
	fi
	pass "working tree is clean"

	if git rev-parse -q --verify "refs/tags/$VERSION" >/dev/null; then
		fail "tag $VERSION already exists"
	fi
	pass "tag $VERSION does not exist yet"

	# Refuse to tag a commit whose sub-modules still pin the previous release.
	# The pins are invisible inside the clone (the replace directives win),
	# but they are what an external consumer resolves: v0.39.0 was tagged with
	# every sub-module pinning root v0.38.7, so `go get .../markdown@v0.39.0`
	# failed to compile in every consumer that did not pin the root itself.
	info "checking that every sibling-module pin is $VERSION"
	PIN_PATTERN="github.com/larsartmann/go-output(/[a-z/-]+)? v[0-9]+\.[0-9]+\.[0-9]+"
	STALE_PINS=""
	for file in go.mod */go.mod */*/go.mod; do
		[ -f "$file" ] || continue
		while IFS= read -r pin; do
			STALE_PINS="$STALE_PINS
  $file: $pin"
		done < <(grep -E "$PIN_PATTERN" "$file" | grep -v " $VERSION" || true)
	done
	if [ -n "$STALE_PINS" ]; then
		echo -e "sibling pins that differ from $VERSION:$STALE_PINS" >&2
		fail "run scripts/bump-sibling-pins.sh $VERSION, commit it, and let CI go green on that commit before tagging (docs/RELEASE_CHECKLIST.md, step 2b)"
	fi
	pass "every sibling-module pin is $VERSION"

	# Refuse to cut a release while CI on this commit is red or still running
	# (the v0.38.6 lesson: the gate ran local checks only while an unknowable-red
	# CI check existed on the exact commit being tagged).
	info "checking latest CI run on this commit"
	if ! command -v gh >/dev/null 2>&1; then
		fail "gh CLI not found — required to verify CI is green before tagging"
	fi
	CI_RUN=$(gh run list --workflow ci.yml --commit "$(git rev-parse HEAD)" --limit 1 \
		--json status,conclusion 2>/dev/null) || CI_RUN=""
	if [ -z "$CI_RUN" ]; then
		fail "no CI run found for $(git rev-parse HEAD) — push the commit and let CI finish first"
	fi
	RUN_STATUS=$(echo "$CI_RUN" | sed -n 's/.*"status":"\([^"]*\)".*/\1/p')
	RUN_CONCLUSION=$(echo "$CI_RUN" | sed -n 's/.*"conclusion":"\([^"]*\)".*/\1/p')
	case "$RUN_STATUS" in
	completed)
		if [ "$RUN_CONCLUSION" != "success" ]; then
			fail "latest CI run on this commit concluded '$RUN_CONCLUSION' — fix CI before tagging"
		fi
		pass "CI on this commit is green"
		;;
	in_progress | queued | pending)
		fail "CI is still $RUN_STATUS on this commit — wait for it to finish before tagging"
		;;
	*)
		fail "unexpected CI run status '$RUN_STATUS' — inspect with: gh run list --commit $(git rev-parse HEAD)"
		;;
	esac
fi

if [ ! -f go.work ]; then
	fail "go.work not found — run scripts/setup-workspace.sh first"
fi
pass "go.work present"

# ---------------------------------------------------------------------------
# Module list (mirrors flake.nix `modules`)
# ---------------------------------------------------------------------------
MODULES=(
	"." "bdd" "d2" "daghtml" "delimited" "escape" "examples"
	"graph" "integration" "markdown" "markup" "nom" "plantuml"
	"serialization" "table" "testhelpers" "testhelpers/graphtest" "tree" "tui"
)

# Modules that carry concurrency-sensitive code and warrant -race.
RACE_MODULES=("nom" "tui" "integration")

echo
info "go version: $(go version)"

# ---------------------------------------------------------------------------
# 1. Build every module
# ---------------------------------------------------------------------------
echo
info "building all modules (go build ./...)"
for mod in "${MODULES[@]}"; do
	(cd "$mod" && GOWORK=off go build ./...) || fail "build failed in $mod"
done
pass "all modules build"

# ---------------------------------------------------------------------------
# 2. Test every module
# ---------------------------------------------------------------------------
echo
info "testing all modules (go test ./... -timeout 120s -coverprofile=cover.out)"
for mod in "${MODULES[@]}"; do
	(cd "$mod" && GOWORK=off CGO_ENABLED=1 go test -count=1 -timeout 120s -coverprofile=cover.out ./...) ||
		fail "tests failed in $mod"
done
pass "all modules pass tests"

# ---------------------------------------------------------------------------
# 3. Coverage thresholds (mirrors ci.yml "Check coverage thresholds")
# ---------------------------------------------------------------------------
echo
info "checking coverage thresholds (min 80%, test-support modules exempt)"
MIN_COVERAGE=80
# Keep in sync with ci.yml: examples are self-contained docs, bdd is Ginkgo
# infrastructure, testhelpers/graphtest holds shared fixtures — consumers'
# tests exercise them, in-module go test cannot.
NO_THRESHOLD=" examples bdd testhelpers/graphtest "
COV_FAILED=""
for mod in "${MODULES[@]}"; do
	if [ -f "$mod/cover.out" ]; then
		COV=$(cd "$mod" && go tool cover -func=cover.out | grep total | awk '{print $3}' | sed 's/%//')
		echo "$mod: ${COV}% coverage"
		if [[ "$NO_THRESHOLD" != *" $mod "* ]] && awk -v cov="$COV" -v min="$MIN_COVERAGE" 'BEGIN { exit !(cov + 0 < min + 0) }'; then
			COV_FAILED="$COV_FAILED $mod(${COV}%)"
		fi
		rm -f "$mod/cover.out"
	fi
done
if [ -n "$COV_FAILED" ]; then
	fail "coverage below ${MIN_COVERAGE}% in:$COV_FAILED"
fi
pass "coverage thresholds met"

# ---------------------------------------------------------------------------
# 4. Benchmarks (mirrors release.yml "Run benchmarks")
# ---------------------------------------------------------------------------
echo
info "running benchmarks (go test -run=^$ -bench=. -benchmem)"
for mod in "${MODULES[@]}"; do
	(cd "$mod" && GOWORK=off go test -run=^$ -bench=. -benchmem ./...) ||
		fail "benchmarks failed in $mod"
done
pass "benchmarks clean"

# ---------------------------------------------------------------------------
# 5. Race tests on concurrency-sensitive modules
# ---------------------------------------------------------------------------
echo
info "race-testing: ${RACE_MODULES[*]}"
for mod in "${RACE_MODULES[@]}"; do
	(cd "$mod" && GOWORK=off CGO_ENABLED=1 go test -race -count=1 ./...) ||
		fail "race test failed in $mod"
done
pass "race tests clean"

# ---------------------------------------------------------------------------
# 6. Lint every module (golangci-lint)
# ---------------------------------------------------------------------------
echo
info "linting all modules (golangci-lint run ./...)"
command -v golangci-lint >/dev/null 2>&1 ||
	fail "golangci-lint not found — run inside 'nix develop' or install from golangci-lint.run"
for mod in "${MODULES[@]}"; do
	(cd "$mod" && GOWORK=off golangci-lint run ./...) ||
		fail "lint failed in $mod"
done
pass "lint clean"

# ---------------------------------------------------------------------------
# 7. Vulnerability scan (govulncheck)
# ---------------------------------------------------------------------------
echo
info "running govulncheck across all modules"
command -v govulncheck >/dev/null 2>&1 ||
	fail "govulncheck not found — install: go install golang.org/x/vuln/cmd/govulncheck@latest"
for mod in "${MODULES[@]}"; do
	(cd "$mod" && GOWORK=off govulncheck ./...) ||
		fail "govulncheck failed in $mod"
done
pass "govulncheck clean"

# ---------------------------------------------------------------------------
# 8. Code duplication gate (art-dupl -t 4, production threshold per ADR 008)
# ---------------------------------------------------------------------------
echo
info "checking for harmful code duplication (art-dupl -t 4)"
command -v art-dupl >/dev/null 2>&1 ||
	fail "art-dupl not found — install: go install github.com/LarsArtmann/art-dupl/cmd/art-dupl@v0.6.2"
DUP_OUTPUT=$(find . -name '*.go' -not -path './vendor/*' -print0 |
	xargs -0 art-dupl -t 4 2>/dev/null)
# Summary formats differ by version: v0.6.1 prints "Detected N clone groups,
# 0 shown (...)" (only the "shown" count is actionable), v0.6.2 prints
# "Found total 0 clone groups." — both are clean at zero. Anything else
# (including bare listings from older versions) is a gate failure.
if [ -n "$DUP_OUTPUT" ]; then
	if ! echo "$DUP_OUTPUT" | grep -qE '(^|,) 0 shown|total 0 clone groups'; then
		echo "$DUP_OUTPUT" | head -20
		fail "art-dupl reported actionable clones at t=4 (production gate per ADR 008). \
Run 'art-dupl -t 4' to review clone groups."
	fi
fi
pass "no harmful duplication (t=4 production gate)"

# ---------------------------------------------------------------------------
# 9. Golden-file freshness (renderers with golden tests)
# ---------------------------------------------------------------------------
echo
info "checking golden-file freshness"
GOLDEN_MODULES=("d2" "daghtml" "graph" "nom" "plantuml" "serialization" "table" "tree")
for mod in "${GOLDEN_MODULES[@]}"; do
	(cd "$mod" && GOWORK=off go test -run Golden -count=1 ./...) ||
		fail "golden-file tests failed in $mod — output drifted. \
Regenerate: (cd $mod && go test -run Golden -update)"
done
pass "golden files match current output"

# ---------------------------------------------------------------------------
# 10. Tag-family parity check (verify the latest release has all 17 tags)
# ---------------------------------------------------------------------------
# Submodules that get release tags (excludes test-only: examples, integration).
# Keep in sync with scripts/tag-release.sh and .github/workflows/release.yml.
TAGGED_SUBMODULES=(
	bdd d2 daghtml delimited escape graph markdown markup
	nom plantuml serialization table testhelpers testhelpers/graphtest tree tui
)

echo
info "checking tag-family parity for the latest release"
LATEST_ROOT=$(git tag --list 'v[0-9]*' --sort=-v:refname | grep -v '/' | head -1 || true)
if [ -n "$LATEST_ROOT" ]; then
	LATEST_VER="${LATEST_ROOT#v}"
	EXPECTED=$((1 + ${#TAGGED_SUBMODULES[@]}))
	ACTUAL=$(git tag -l "*v${LATEST_VER}" | wc -l)
	if [ "$ACTUAL" -ne "$EXPECTED" ]; then
		fail "latest release $LATEST_ROOT has $ACTUAL tags, expected $EXPECTED (root + ${#TAGGED_SUBMODULES[@]} submodules). Missing: $(comm -23 <(
			echo "$LATEST_ROOT"
			printf '%s/v%s\n' "${TAGGED_SUBMODULES[@]}" "$LATEST_VER" | sort
		) <(git tag -l "*v${LATEST_VER}" | sort))"
	fi

	# Verify all tags are annotated (not lightweight)
	NON_ANNOTATED=""
	for t in $(git tag -l "*v${LATEST_VER}"); do
		if [ "$(git cat-file -t "$t")" != "tag" ]; then
			NON_ANNOTATED="$NON_ANNOTATED $t"
		fi
	done
	if [ -n "$NON_ANNOTATED" ]; then
		fail "lightweight tags found (should be annotated):$NON_ANNOTATED"
	fi

	pass "release $LATEST_ROOT has $EXPECTED annotated tags (parity OK)"
else
	echo "  (no releases yet — skipping parity check)"
fi

# ---------------------------------------------------------------------------
# Done
# ---------------------------------------------------------------------------
echo
echo -e "${GREEN}========================================================${NC}"
echo -e "${GREEN}  All pre-tag checks passed${NC}"
echo -e "${GREEN}========================================================${NC}"
