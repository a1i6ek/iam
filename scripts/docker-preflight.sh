#!/usr/bin/env bash
#
# Before make docker-up: the stack's network has a fixed subnet (the API
# trusts the apps by address), so a network another project left on it, such
# as the stack from before the rename (id-service), stops compose with
# "Pool overlaps with other one on this address space". Says which and how.
set -euo pipefail

cd "$(dirname "$0")/.."

project=iam-service
subnet="$(grep -o 'subnet: [0-9./]*' docker-compose.stack.yml | head -1 | cut -d' ' -f2)"
[[ -n $subnet ]] || { echo "docker-preflight: no subnet in docker-compose.stack.yml" >&2; exit 1; }

blocked=0
while IFS= read -r network; do
	[[ -n $network ]] || continue
	read -r name owner subnets < <(docker network inspect "$network" \
		--format '{{.Name}} {{index .Labels "com.docker.compose.project"}} {{range .IPAM.Config}}{{.Subnet}} {{end}}')
	[[ " $subnets " == *" $subnet "* && $owner != "$project" ]] || continue
	blocked=1
	echo "docker-preflight: the network $name${owner:+ (project $owner)} holds $subnet, which the stack needs." >&2
	if [[ -n $owner ]]; then
		echo "  take its project down first: docker compose -p $owner down" >&2
	else
		echo "  remove it once nothing uses it: docker network rm $name" >&2
	fi
done < <(docker network ls -q)

exit "$blocked"
