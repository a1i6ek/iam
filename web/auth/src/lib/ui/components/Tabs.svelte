<script lang="ts">
	import type { Snippet } from 'svelte';
	import { SvelteSet } from 'svelte/reactivity';
	import TabList, { type Tab } from './TabList.svelte';

	type Props = {
		tabs: Tab[];
		value: string;
		label: string;
		panel: Snippet<[string]>;
	};

	let { tabs, value = $bindable(), label, panel }: Props = $props();

	const id = $props.id();

	const tabId = (tab: string) => `${id}-tab-${tab}`;
	const panelId = (tab: string) => `${id}-panel-${tab}`;

	// A panel once opened is kept, hidden: what was typed in it stays.
	const opened = new SvelteSet<string>();

	$effect(() => {
		opened.add(value);
	});
</script>

<div class="stack">
	<TabList {tabs} bind:value {label} {tabId} {panelId} />

	{#each tabs as tab (tab.value)}
		{#if opened.has(tab.value) || tab.value === value}
			<div
				class="panel"
				role="tabpanel"
				id={panelId(tab.value)}
				aria-labelledby={tabId(tab.value)}
				hidden={tab.value !== value}
			>
				{@render panel(tab.value)}
			</div>
		{/if}
	{/each}
</div>

<style>
	.stack {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
		min-width: 0;
	}

	.panel {
		min-width: 0;
	}
</style>
