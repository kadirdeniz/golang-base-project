#!/usr/bin/env bash
set -euo pipefail

root="$(cd "$(git -C "$(dirname "$0")" rev-parse --show-toplevel)" && pwd -P)"
common="$(cd "$root" && cd "$(git rev-parse --git-common-dir)" && pwd -P)"
main="$(dirname "$common")"
prefix="$(awk '$1 == "module" { n = split($2, part, "/"); print part[n]; exit }' "$root/go.mod")"

if [ "$root" = "$main" ]; then
	name=main
	first=0
else
	name="$(basename "$root")"
	first=1
fi

project="$(printf '%s' "$prefix-$name" | tr '[:upper:]' '[:lower:]' | tr -c 'a-z0-9_-' '-')"
e2e_project="e2e-$project"
slots="$common/env-slots"
max=9

compose() {
	docker compose -p "$project" --env-file "$root/.env.development" -f "$root/deployments/compose.yaml" "$@"
}

e2e_compose() {
	docker compose -p "$e2e_project" --env-file "$root/.env.development" -f "$root/deployments/compose.e2e.yaml" "$@"
}

set_ports() {
	export DB_PORT=$((5432 + $1 * 10))
	export API_PORT=$((8080 + $1 * 10))
	export WEB_PORT=$((3000 + $1 * 10))
}

slot_project() {
	sed -n 1p "$1"
}

slot_checkout() {
	sed -n 2p "$1"
}

missing() {
	local checkout
	checkout="$(slot_checkout "$1")"
	[ -n "$checkout" ] && [ ! -d "$checkout" ]
}

own_slot() {
	local file
	for file in "$slots"/[0-9]*; do
		if [ -f "$file" ] && [ "$(slot_project "$file")" = "$project" ]; then
			basename "$file"
			return
		fi
	done
}

dotenv() {
	local line key value number=0
	while IFS= read -r line || [ -n "$line" ]; do
		number=$((number + 1))
		case "$line" in
		'' | '#'*) continue ;;
		esac

		key="${line%%=*}"
		value="${line#*=}"
		case "$key" in
		"$line" | '' | [0-9]* | *[!A-Za-z0-9_]*)
			echo "$1:$number: expected KEY=VALUE" >&2
			exit 1
			;;
		esac

		case "$value" in
		\"*\" | \'*\')
			value="${value#?}"
			value="${value%?}"
			;;
		esac

		if [ -z "${!key+x}" ]; then
			export "$key=$value"
		fi
	done < "$1"
}

load() {
	local slot
	if [ -f "$root/.env" ]; then
		dotenv "$root/.env"
	fi
	dotenv "$root/.env.development"

	slot="$(own_slot)"
	if [ -n "$slot" ]; then
		set_ports "$slot"
	fi
}

port_busy() {
	(exec 3<>"/dev/tcp/127.0.0.1/$1") 2>/dev/null
}

slot_busy() {
	set_ports "$1"
	port_busy "$DB_PORT" || port_busy "$API_PORT" || port_busy "$WEB_PORT"
}

project_exists() {
	local ids
	ids="$(docker ps -aq --filter "label=com.docker.compose.project=$1")" || exit 1
	[ -n "$ids" ]
}

lock() {
	mkdir -p "$slots"
	until mkdir "$slots/.lock" 2>/dev/null; do
		if [ -n "$(find "$slots/.lock" -maxdepth 0 -mmin +15 2>/dev/null)" ]; then
			rmdir "$slots/.lock" 2>/dev/null || true
			continue
		fi
		echo "Waiting for another environment to start..." >&2
		sleep 2
	done
	trap 'rmdir "$slots/.lock" 2>/dev/null || true' EXIT
}

unlock() {
	rmdir "$slots/.lock" 2>/dev/null || true
	trap - EXIT
}

allocate() {
	local file slot
	for file in "$slots"/[0-9]*; do
		if [ -f "$file" ] && ! project_exists "$(slot_project "$file")"; then
			rm -f "$file"
		fi
	done

	slot="$(own_slot)"
	if [ -z "$slot" ]; then
		slot=$first
		while [ -f "$slots/$slot" ] || slot_busy "$slot"; do
			slot=$((slot + 1))
			if [ "$slot" -gt "$max" ]; then
				echo "No free environment slot between $first and $max." >&2
				exit 1
			fi
		done
	fi

	printf '%s\n%s\n' "$project" "$root" > "$slots/$slot"
	set_ports "$slot"
}

urls() {
	local slot
	slot="$(own_slot)"
	if [ -z "$slot" ]; then
		echo "The $project environment is not running."
		return
	fi

	set_ports "$slot"
	cat <<EOF
API:      http://localhost:$API_PORT/api/v1
Swagger:  http://localhost:$API_PORT/swagger
Web:      http://localhost:$WEB_PORT
Postgres: localhost:$DB_PORT
EOF
}

up() {
	load
	lock
	allocate
	compose up -d --wait
	unlock
	urls
}

down() {
	local slot
	load
	compose down --volumes --remove-orphans
	slot="$(own_slot)"
	if [ -n "$slot" ]; then
		rm -f "$slots/$slot"
	fi
}

e2e() {
	local code=0
	load
	mkdir -p "$root/test/e2e/playwright-report" "$root/test/e2e/test-results"
	trap 'e2e_compose down --volumes --remove-orphans || true' EXIT
	trap 'exit 130' INT
	trap 'exit 143' TERM

	e2e_compose build || code=$?
	if [ "$code" -eq 0 ]; then
		e2e_compose run --rm e2e || code=$?
		if [ "$code" -ne 0 ]; then
			e2e_compose logs --no-color --tail 200 migrate api web >&2 || true
		fi
	fi
	exit "$code"
}

list() {
	local file slot checkout
	printf '%-6s%-48s%-10s%-6s%-6s%s\n' SLOT PROJECT POSTGRES API WEB CHECKOUT
	for file in "$slots"/[0-9]*; do
		if [ -f "$file" ]; then
			slot="$(basename "$file")"
			checkout="$(slot_checkout "$file")"
			if missing "$file"; then
				checkout=missing
			fi
			set_ports "$slot"
			printf '%-6s%-48s%-10s%-6s%-6s%s\n' "$slot" "$(slot_project "$file")" "$DB_PORT" "$API_PORT" "$WEB_PORT" "$checkout"
		fi
	done
}

prune() {
	local file
	lock
	for file in "$slots"/[0-9]*; do
		if [ -f "$file" ] && missing "$file"; then
			docker compose -p "$(slot_project "$file")" down --volumes --remove-orphans
			rm -f "$file"
		fi
	done
	unlock
}

run() {
	local slot
	load
	slot="$(own_slot)"
	if [ -z "$slot" ] || [ -z "$(compose ps -q --status running postgres)" ]; then
		up >&2
		slot="$(own_slot)"
	fi

	set_ports "$slot"
	exec "$@"
}

usage() {
	echo "Usage: scripts/env.sh <up | down | urls | logs [service] | e2e | ls | prune | run <command...>>" >&2
	exit 2
}

command="${1:-}"
if [ "$#" -gt 0 ]; then
	shift
fi

case "$command" in
up) up ;;
down) down ;;
urls) urls ;;
logs)
	load
	compose logs --tail 200 "$@"
	;;
e2e) e2e ;;
ls) list ;;
prune) prune ;;
run)
	if [ "$#" -eq 0 ]; then
		usage
	fi
	run "$@"
	;;
*) usage ;;
esac
