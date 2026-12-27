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
slots="$common/env-slots"
max=9

compose() {
	docker compose -p "$project" --env-file "$root/.env.development" -f "$root/deployments/compose.yaml" "$@"
}

set_ports() {
	export DB_PORT=$((5432 + $1 * 10))
	export API_PORT=$((8080 + $1 * 10))
}

own_slot() {
	local file
	for file in "$slots"/[0-9]*; do
		if [ -f "$file" ] && [ "$(cat "$file")" = "$project" ]; then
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
	port_busy "$DB_PORT" || port_busy "$API_PORT"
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
		if [ -f "$file" ] && ! project_exists "$(cat "$file")"; then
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
		printf '%s\n' "$project" > "$slots/$slot"
	fi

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

list() {
	local file slot
	printf '%-6s%-48s%-10s%s\n' SLOT PROJECT POSTGRES API
	for file in "$slots"/[0-9]*; do
		if [ -f "$file" ]; then
			slot="$(basename "$file")"
			set_ports "$slot"
			printf '%-6s%-48s%-10s%s\n' "$slot" "$(cat "$file")" "$DB_PORT" "$API_PORT"
		fi
	done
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
	echo "Usage: scripts/env.sh <up | down | urls | logs [service] | ls | run <command...>>" >&2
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
ls) list ;;
run)
	if [ "$#" -eq 0 ]; then
		usage
	fi
	run "$@"
	;;
*) usage ;;
esac
