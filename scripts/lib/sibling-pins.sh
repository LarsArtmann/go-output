# shellcheck shell=bash
# sibling-pins.sh — the one definition of "a sibling-module pin", shared by
# bump-sibling-pins.sh, pre-tag-check.sh and verify-consumer-build.sh.
#
# Source it, never execute it. It lives in one file because three copies of
# the pattern went blind the same way: the sub-module class had no digit and
# the separator had to be a space, so no script ever saw a `d2` pin. v0.39.1
# was tagged with examples/ and integration/ still pinning d2 at v0.39.0
# while every gate passed. pre-tag-check.sh runs sibling_pins_self_test before
# it relies on the pattern, so the gate fails instead of going blind again.

SIBLING_MODULE_PATH="github.com/larsartmann/go-output"

# A require line: optional leading whitespace and the `require` keyword (a
# module with one requirement writes it on a single line), the module path, an
# optional sub-path of any non-blank characters, any whitespace, then a
# semantic version. Anchored at the line start so that replace lines and
# comments are never pins.
SIBLING_MODULE_PATH_REGEX="${SIBLING_MODULE_PATH//./\\.}"
SIBLING_PIN_PATTERN="^[[:space:]]*(require[[:space:]]+)?${SIBLING_MODULE_PATH_REGEX}(/[^[:space:]]+)?[[:space:]]+v[0-9]+\.[0-9]+\.[0-9]+"

# sibling_pin_files — the repository's go.mod files that can pin a sibling: the
# root's and every module's up to two directories deep, relative to the
# working directory. Unmatched globs stay literal; sibling_pins_stale skips
# names that do not exist.
sibling_pin_files() {
	printf '%s\n' ./go.mod ./*/go.mod ./*/*/go.mod
}

# sibling_pin_paths FILE — the sibling module paths pinned in a go.mod, one per
# line, sorted and unique. FILE may be /dev/stdin.
sibling_pin_paths() {
	{ grep -oE "$SIBLING_PIN_PATTERN" "$1" || true; } |
		awk '{print $(NF - 1)}' | LC_ALL=C sort -u
}

# sibling_pins_stale VERSION [FILE...] — print "<file>: <line>" for every pin
# whose version is not exactly VERSION. Without FILE every go.mod of the
# repository is read (sibling_pin_files). A longer version that merely starts
# with VERSION (v9.9.10 for v9.9.1) is stale.
sibling_pins_stale() {
	local version="$1"
	shift
	if [ "$#" -eq 0 ]; then
		while IFS= read -r file; do
			set -- "$@" "$file"
		done < <(sibling_pin_files)
	fi

	local file
	for file in "$@"; do
		[ -e "$file" ] || continue
		grep -E "$SIBLING_PIN_PATTERN" "$file" |
			grep -vE "[[:space:]]${version//./\\.}([[:space:]]|$)" |
			sed "s|^|$file: |" || true
	done
}

# sibling_pins_self_test — prove the pattern sees digits, tabs, single-line
# requires and the version-prefix trap. Prints nothing and returns 0 on
# success; prints what it misread and returns 1 otherwise.
sibling_pins_self_test() {
	local fixture=$'module example.com/probe\n\ngo 1.27\n\nrequire (\n\tgithub.com/larsartmann/go-output v9.9.9\n\tgithub.com/larsartmann/go-output/d2 v9.9.9\n\tgithub.com/larsartmann/go-output/graph v9.9.10\n\tgithub.com/larsartmann/go-output/nom v0.1.0\n\tgithub.com/larsartmann/go-output/tree v9.9.9 // indirect\n)\n\nrequire github.com/larsartmann/go-output/markup v0.2.0 // indirect\n\nreplace github.com/larsartmann/go-output/d2 => ../d2\n'
	local want_paths='github.com/larsartmann/go-output github.com/larsartmann/go-output/d2 github.com/larsartmann/go-output/graph github.com/larsartmann/go-output/markup github.com/larsartmann/go-output/nom github.com/larsartmann/go-output/tree'

	local paths stale_modules
	paths="$(sibling_pin_paths /dev/stdin <<<"$fixture" | tr '\n' ' ')"
	stale_modules="$(sibling_pins_stale v9.9.9 /dev/stdin <<<"$fixture" | tr -s ' \t' '\n' | grep "^$SIBLING_MODULE_PATH" | tr '\n' ' ')"

	if [ "$paths" != "$want_paths " ]; then
		echo "the sibling-pin pattern reads these modules: $paths(want: $want_paths)" >&2

		return 1
	fi

	if [ "$stale_modules" != "${SIBLING_MODULE_PATH}/graph ${SIBLING_MODULE_PATH}/nom ${SIBLING_MODULE_PATH}/markup " ]; then
		echo "the sibling-pin gate reports these stale pins at v9.9.9: $stale_modules(want: graph nom markup)" >&2

		return 1
	fi

	if [ -z "$(sibling_pins_stale v9.9.1 /dev/stdin <<<"$fixture")" ]; then
		echo "the sibling-pin gate treats v9.9.9 and v9.9.10 pins as v9.9.1" >&2

		return 1
	fi
}
