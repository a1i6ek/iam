<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import type { Admin } from '#lib/api/index.js';
	import { HeaderSearch } from '#lib/ui/index.js';
	import { searchPages } from './sidebar/search';
	import { visibleGroups } from './sidebar/sections';

	const groups = $derived(visibleGroups(page.data.admin as Admin | undefined));
</script>

<HeaderSearch
	label="Search the admin panel"
	placeholder="Search pages"
	empty="No page matches"
	search={(query) => searchPages(groups, query)}
	suggests
	onselect={(match) => void goto(resolve(match.route))}
/>
