<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { useShell } from '#lib/state/shell.svelte.js';
	import { SearchDialog } from '#lib/ui/index.js';
	import { searchPages } from './sidebar/search';
	import type { SidebarGroup } from './sidebar/sections';

	type Props = { groups: SidebarGroup[] };

	let { groups }: Props = $props();

	const shell = useShell();
</script>

<SearchDialog
	bind:open={shell.searchOpen}
	label="Search pages"
	placeholder="Search pages"
	empty="No page matches"
	search={(query) => searchPages(groups, query)}
	onselect={(match) => {
		// The page chosen may be the one already open, which closes nothing.
		shell.panelOpen = false;
		void goto(resolve(match.route));
	}}
/>
