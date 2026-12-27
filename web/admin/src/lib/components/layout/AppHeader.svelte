<script lang="ts">
	import { MediaQuery } from 'svelte/reactivity';
	import { resolve } from '$app/paths';
	import type { Admin } from '#lib/api/index.js';
	import { BRAND } from '#lib/brand.js';
	import { useShell } from '#lib/state/shell.svelte.js';
	import { AppBar, IconButton } from '#lib/ui/index.js';
	import AccountMenu from './AccountMenu.svelte';
	import ApiCollectionButton from './ApiCollectionButton.svelte';
	import PageSearch from './PageSearch.svelte';
	import ThemeToggle from './ThemeToggle.svelte';

	type Props = { admin: Admin };

	let { admin }: Props = $props();

	const shell = useShell();
	const narrow = new MediaQuery('max-width: 47.99rem', false);
	const expanded = $derived(narrow.current ? shell.panelOpen : !shell.collapsed);
</script>

<AppBar home={resolve('/(panel)')} homeLabel="{BRAND.company}, admin panel">
	{#snippet before()}
		<IconButton
			icon="ri-menu-line"
			label={expanded ? 'Hide the menu' : 'Show the menu'}
			{expanded}
			controls="sidebar"
			onclick={() => (narrow.current ? (shell.panelOpen = !shell.panelOpen) : shell.toggle())}
		/>
	{/snippet}

	{#snippet search()}<PageSearch />{/snippet}

	{#snippet end()}
		<ApiCollectionButton />
		<ThemeToggle />
		<span class="divider" aria-hidden="true"></span>
		<AccountMenu {admin} />
	{/snippet}
</AppBar>

<style>
	.divider {
		width: var(--vk-border-width);
		height: 20px;
		margin: 0 var(--space-1);
		background: var(--color-border);
	}
</style>
