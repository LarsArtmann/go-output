#!/usr/bin/env bash
# bump-sibling-pins.sh — point every sibling-module pin at the version about
# to be released.
#
# Under Pattern B (ADR 009) a sub-module's go.mod both carries a `replace`
# directive for each sibling and pins a real published version for consumers.
# The pin is invisible inside the clone (the replace always wins), but it is
# what an external consumer resolves. When the tagged commit still pins the
# PREVIOUS release, `go get <sub-module>@<new>` compiles the new sub-module
# against the old root and fails as soon as the sub-module uses a new root
# API (v0.39.0: `go get .../markdown@v0.39.0` failed with
# `undefined: output.Alignment`).
#
# Run this BEFORE tagging, commit, and let CI go green on that commit:
#
#	scripts/bump-sibling-pins.sh vX.Y.Z
#	nix run .#tidy && nix run .#build && nix run .#test
#	git commit -am "chore(deps): pin sibling modules to vX.Y.Z"
#
# The version does not have to exist yet: each sibling is replaced by a local
# directory, so `go get` only rewrites the pin. scripts/pre-tag-check.sh
# refuses to tag while any pin differs from the release version.
#
# Usage: scripts/bump-sibling-pins.sh <version>
set -euo pipefail
export GOWORK=off

VERSION="${1:?usage: scripts/bump-sibling-pins.sh <version>  (e.g. v0.39.1)}"
if ! [[ "$VERSION" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
	echo "version must look like vX.Y.Z (got: $VERSION)" >&2
	exit 1
fi

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
cd "$ROOT_DIR"

# shellcheck source=scripts/lib/sibling-pins.sh
. "$SCRIPT_DIR/lib/sibling-pins.sh"
sibling_pins_self_test || {
	echo "FAIL: the bump cannot read go.mod pins (scripts/lib/sibling-pins.sh)" >&2
	exit 1
}

UPDATED=0
for file in $(sibling_pin_files); do
	[ -f "$file" ] || continue

	mapfile -t siblings < <(sibling_pin_paths "$file")
	[ "${#siblings[@]}" -gt 0 ] || continue

	if [ -z "$(sibling_pins_stale "$VERSION" "$file")" ]; then
		continue
	fi

	specs=()
	for sibling in "${siblings[@]}"; do
		specs+=("${sibling}@${VERSION}")
	done

	(cd "$(dirname "$file")" && go get "${specs[@]}" >/dev/null)

	module_dir="${file%/*}"
	echo "pinned ${module_dir#./} to $VERSION: ${siblings[*]}"
	UPDATED=$((UPDATED + 1))
done

echo
echo "$UPDATED go.mod file(s) updated. Next: nix run .#tidy && nix run .#build && nix run .#test,"
echo "then commit the pins in the release-prepare commit."
