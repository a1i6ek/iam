#!/usr/bin/env bash
#
# The design system lives in web/ui. Each app keeps a copy of it, whole, in
# src/lib/ui: an app is built from its own directory alone.
#
#   scripts/ui.sh sync    copy web/ui into every app
#   scripts/ui.sh check   fail if an app's copy is not web/ui

set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/../web"

for app in admin auth my; do
	copy="$app/src/lib/ui"
	case "${1:-}" in
	sync)
		mkdir -p "$copy"
		rsync -a --delete ui/ "$copy/"
		;;
	check)
		diff -r ui "$copy" >&2 || {
			echo "web/$copy is not web/ui: edit web/ui, then run make ui" >&2
			exit 1
		}
		;;
	*)
		echo "usage: scripts/ui.sh sync|check" >&2
		exit 2
		;;
	esac
done
