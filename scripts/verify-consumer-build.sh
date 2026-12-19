#!/usr/bin/env bash
# verify-consumer-build.sh — prove that a published release works for an
# external consumer.
#
# For the root module and every tagged sub-module it creates a scratch
# consumer that runs `go get` for the module at VERSION and compiles it, then checks
# that the published go.mod pins every sibling module at VERSION as well.
#
# This is the post-release check the in-repo gates cannot cover: the
# committed `replace` directives hide the version pins inside the clone, so
# a release whose sub-modules still pin the PREVIOUS root version builds
# green here and fails in every consumer that does not pin the root itself
# (v0.39.0: `go get github.com/larsartmann/go-output/markdown@v0.39.0` failed
# with `undefined: output.Alignment`).
#
# Needs network access to the module proxy. The scratch modules go to a
# temporary directory that is trashed on exit.
#
# Usage: scripts/verify-consumer-build.sh <version>
set -uo pipefail
export GOWORK=off
# A plain consumer toolchain: encoding/json/v2 is on by default in Go 1.27.
export GOEXPERIMENT=

VERSION="${1:?usage: scripts/verify-consumer-build.sh <version>  (e.g. v0.39.1)}"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=scripts/lib/sibling-pins.sh
. "$SCRIPT_DIR/lib/sibling-pins.sh"
sibling_pins_self_test || {
	echo "FAIL: the sibling-pin check cannot read go.mod pins (scripts/lib/sibling-pins.sh)" >&2
	exit 1
}

MODULE_PATH="$SIBLING_MODULE_PATH"

# Keep in sync with scripts/tag-release.sh TAGGED_SUBMODULES.
MODULES=(
	. bdd d2 daghtml delimited escape graph markdown markup
	nom plantuml serialization table testhelpers testhelpers/graphtest tree tui
)

# bdd ships test files only, so no consumer can import it; for that module
# the check stops at resolving the version.
UNIMPORTABLE=" bdd "

RED='\033[0;31m'
GREEN='\033[0;32m'
NC='\033[0m'

WORK="$(mktemp -d "${TMPDIR:-/tmp}/go-output-consumer.XXXXXX")"
cleanup() {
	if command -v trash >/dev/null 2>&1; then
		trash "$WORK" >/dev/null 2>&1 || true
	else
		echo "scratch modules left in $WORK (trash not found)" >&2
	fi
}
trap cleanup EXIT

# first_error prints the first compiler diagnostic in a log. Without one it
# prints the first informative line (module downloads are skipped).
first_error() {
	local diagnostic
	diagnostic="$(grep -v '^go: downloading ' "$1" 2>/dev/null | grep -m1 -E '\.go:[0-9]+:[0-9]+: ' || true)"
	if [ -n "$diagnostic" ]; then
		echo "$diagnostic"

		return
	fi

	grep -m1 -E 'invalid version|unknown revision|not found|cannot find module|missing go.sum|unrecognized import path|malformed' \
		"$1" 2>/dev/null && return

	grep -v -e '^go: downloading ' -e '^go: finding ' -e '^go: added ' -e '^go: upgraded ' -e '^go: removed ' \
		"$1" 2>/dev/null | head -n 1
}

# BROKEN: the module does not work for a consumer (does not resolve, or does
# not compile). STALE: it resolves and compiles, but its published go.mod
# still names sibling modules at another version than the release.
BROKEN=()
STALE=()

check_module() {
	local module="$1"
	local name="${module/#./root}"
	local dir="$WORK/${name//\//_}"
	local path="$MODULE_PATH"
	[ "$module" = "." ] || path="$MODULE_PATH/$module"

	mkdir -p "$dir"
	printf 'module example.com/consumer\n\ngo 1.27\n' >"$dir/go.mod"
	printf 'package main\n\nimport _ "%s"\n\nfunc main() {}\n' "$path" >"$dir/main.go"

	local log="$dir/go.log"
	if ! (cd "$dir" && go get "$path@$VERSION" >"$log" 2>&1); then
		BROKEN+=("$name: go get $path@$VERSION failed: $(first_error "$log")")

		return
	fi

	if [[ "$UNIMPORTABLE" != *" $module "* ]]; then
		if ! (cd "$dir" && go build ./... >"$log" 2>&1); then
			BROKEN+=("$name: a consumer cannot compile it: $(first_error "$log")")

			return
		fi
	fi

	local published_go_mod
	published_go_mod="$(cd "$dir" && go mod download -json "$path@$VERSION" 2>"$log" |
		sed -n 's/.*"GoMod": *"\([^"]*\)".*/\1/p' | head -n 1)"
	if [ -z "$published_go_mod" ]; then
		BROKEN+=("$name: cannot locate the published go.mod: $(first_error "$log")")

		return
	fi

	local stale
	stale="$(sibling_pins_stale "$VERSION" "$published_go_mod" | tr -s ' \t' ' ' | tr '\n' ';')"
	if [ -n "$stale" ]; then
		STALE+=("$name: $stale")

		return
	fi

	echo -e "${GREEN}ok${NC}  $name@$VERSION resolves, compiles for a consumer, and pins its siblings at $VERSION"
}

echo "verifying consumer builds for $VERSION"
echo
for module in "${MODULES[@]}"; do
	check_module "$module"
done

echo
if [ "${#BROKEN[@]}" -gt 0 ]; then
	echo -e "${RED}FAIL:${NC} ${#BROKEN[@]} module(s) of $VERSION do not work for a consumer:" >&2
	for failure in "${BROKEN[@]}"; do
		echo "  $failure" >&2
	done
fi

if [ "${#STALE[@]}" -gt 0 ]; then
	[ "${#BROKEN[@]}" -gt 0 ] && echo >&2
	echo -e "${RED}FAIL:${NC} ${#STALE[@]} module(s) of $VERSION compile for a consumer but pin sibling modules at another version:" >&2
	for failure in "${STALE[@]}"; do
		echo "  $failure" >&2
	done
fi

if [ "${#BROKEN[@]}" -gt 0 ] || [ "${#STALE[@]}" -gt 0 ]; then
	echo >&2
	echo "Stale sibling pins: cut a patch release with scripts/bump-sibling-pins.sh run BEFORE tagging" >&2
	echo "(docs/RELEASE_CHECKLIST.md, step 2b). Until then a consumer can pin the root module" >&2
	echo "and every used sub-module at $VERSION explicitly." >&2
	exit 1
fi

echo -e "${GREEN}every module of $VERSION installs and compiles for an external consumer${NC}"
