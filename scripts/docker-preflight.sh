#!/usr/bin/env bash
#
# Before make docker-up: the stack's network has a fixed subnet (the API
# trusts the apps by address), so another network on any range that overlaps
# it, such as a /16 Docker gave some other project, stops compose with
# "Pool overlaps with other one on this address space". Says which, and how
# to move.
set -euo pipefail

cd "$(dirname "$0")/.."

project=iam-service

# The subnet as compose resolves it, IAM_DOCKER_NETWORK from .env.prod in.
subnet="$(docker compose config 2>/dev/null | grep -o 'subnet: [0-9./]*' | head -1 | cut -d' ' -f2 || true)"
[[ -n $subnet ]] || subnet="$(grep -o 'subnet: .*' docker-compose.stack.yml | head -1 | sed -E 's/.*:-([0-9.]+)\}\.0\/24.*/\1.0\/24/')"

number() {
	local a b c d
	IFS=. read -r a b c d <<<"$1"
	echo $(((a << 24) | (b << 16) | (c << 8) | d))
}

# overlaps <cidr> <cidr>: whether the two ranges share an address.
overlaps() {
	local bits=$((${1#*/} < ${2#*/} ? ${1#*/} : ${2#*/}))
	local mask=$(((0xFFFFFFFF << (32 - bits)) & 0xFFFFFFFF))
	(($(($(number "${1%/*}") & mask)) == $(($(number "${2%/*}") & mask))))
}

blocked=0
while IFS= read -r network; do
	[[ -n $network ]] || continue
	read -r name owner subnets < <(docker network inspect "$network" \
		--format '{{.Name}} {{if index .Labels "com.docker.compose.project"}}{{index .Labels "com.docker.compose.project"}}{{else}}-{{end}} {{range .IPAM.Config}}{{.Subnet}} {{end}}')
	[[ $owner == - ]] && owner=
	[[ $owner == "$project" ]] && continue
	for other in $subnets; do
		[[ $other == *.*.*.*/* ]] || continue # IPv6 cannot overlap it
		overlaps "$subnet" "$other" || continue
		blocked=1
		echo "docker-preflight: the network $name ($other${owner:+, project $owner}) overlaps $subnet, which the stack needs." >&2
		if [[ $owner == id-service ]]; then
			echo "  it is the stack from before the rename: docker compose -p id-service down" >&2
		fi
	done
done < <(docker network ls -q)

if ((blocked)); then
	echo "  or set IAM_DOCKER_NETWORK in .env.prod to a free /24's first three numbers (say 10.250.0, outside Docker's own pools)," >&2
	echo "  and allow that range in pg_hba.conf and the firewall (DEPLOY.md)." >&2
fi
exit "$blocked"
