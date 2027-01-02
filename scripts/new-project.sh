#!/usr/bin/env bash
set -euo pipefail

base=golang-base-project
module_pattern='^[a-z0-9.-]+(/[A-Za-z0-9._-]+)+$'
name_pattern='^[a-z][a-z0-9-]*$'
placeholder='Describe this project here: what it does and who it is for. This paragraph is a placeholder; replace it.'

fail() {
	echo "new-project: $1" >&2
	exit 1
}

replace_in() {
	local pattern="$1"
	shift
	git grep -lzIF -e "$pattern" -- "$@" | xargs -0 perl -pi -e 's/\Q$ENV{FROM}\E/$ENV{TO}/g'
}

main() {
	[ $# -eq 1 ] || fail "usage: scripts/new-project.sh <module path>, for example github.com/acme/todo-app"
	local module="$1"
	[[ "$module" =~ $module_pattern ]] || fail "not a module path: $module"
	[[ "$module" != *"$base"* ]] || fail "the module path must not contain $base: $module"
	local name="${module##*/}"
	[[ "$name" =~ $name_pattern ]] || fail "the project name must match $name_pattern: $name"

	local root
	root="$(git -C "$(dirname "$0")" rev-parse --show-toplevel 2>/dev/null)" || fail "not inside a git checkout"
	cd "$root"

	[ -z "$(git status --porcelain)" ] || fail "the working tree is not clean; commit or remove your changes first"

	local old
	old="$(awk '$1 == "module" { print $2; exit }' go.mod)"
	[ "${old##*/}" = "$base" ] || fail "the module is already renamed: $old"
	[ "$old" != "$module" ] || fail "the module path is unchanged"

	local file
	for file in CLAUDE.md README.md; do
		grep -q '^<!-- project:start -->$' "$file" && grep -q '^<!-- project:end -->$' "$file" || fail "$file has no project markers"
	done
	grep -q '^<!-- decisions:start -->$' CLAUDE.md && grep -q '^<!-- decisions:end -->$' CLAUDE.md || fail "CLAUDE.md has no decisions markers"

	set -o errtrace
	trap 'echo "new-project: failed; undo with: git checkout -- . && git clean -fd" >&2' ERR

	go mod edit -module "$module"
	FROM="$old" TO="$module" replace_in "$old" . ':!scripts/new-project.sh'
	FROM="$base" TO="$name" replace_in "$base" . ':!docs' ':!scripts/new-project.sh'

	rm -rf docs/research
	find docs/superpowers/specs docs/superpowers/plans -mindepth 1 -delete
	touch docs/superpowers/specs/.gitkeep docs/superpowers/plans/.gitkeep
	find docs/decisions -name '[0-9]*.md' -delete

	PLACEHOLDER="$placeholder" perl -0pi -e 's/(<!-- project:start -->\n).*?(<!-- project:end -->)/$1$ENV{PLACEHOLDER}\n$2/s' CLAUDE.md README.md
	perl -0pi -e 's/(<!-- decisions:start -->\n).*?(<!-- decisions:end -->)/$1$2/s' CLAUDE.md
	perl -0pi -e 's/\n^## Start a new project from this repository\n.*?(?=^## |\z)//ms' README.md

	make generate
	rm scripts/new-project.sh
	trap - ERR

	cat <<NEXT
Created $module from this repository.

Next steps:
  1. Review the diff: git status && git diff
  2. Check LICENSE: it is Apache 2.0 with no copyright holder.
  3. Replace the placeholder paragraph in CLAUDE.md and README.md.
  4. Start a fresh history: rm -rf .git && git init -b main
     then git add -A && git commit. This first commit on main is the one exception to "never commit to main".
  5. git branch dev, git remote add origin <url>, git push -u origin main dev
  6. Run make env-up, then the done gate in CLAUDE.md.
  7. Replace the todo example with your first feature, following its pattern.
NEXT
}

main "$@"
exit
