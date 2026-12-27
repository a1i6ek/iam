<script lang="ts">
	import Badge from './Badge.svelte';
	import CellEmpty from './CellEmpty.svelte';
	import Tooltip from './Tooltip.svelte';

	/** The first few of a list in a table, the rest behind a count. */
	type Props = {
		tags: readonly string[];
		few?: number;
		mono?: boolean;
	};

	let { tags, few = 2, mono = false }: Props = $props();

	const rest = $derived(tags.slice(few));
</script>

<span class="cell-tags">
	{#each tags.slice(0, few) as tag, index (index)}
		<Badge size="sm" {mono}>{tag}</Badge>
	{:else}
		<CellEmpty />
	{/each}
	{#if rest.length > 0}
		<Tooltip label={rest.join(', ')}><span class="more">+{rest.length}</span></Tooltip>
	{/if}
</span>

<style>
	.cell-tags {
		display: inline-flex;
		align-items: center;
		gap: var(--space-1);
	}

	.more {
		color: var(--color-text-hint);
		font: var(--font-body-sm);
	}

	@container data-table (max-width: 40rem) {
		.cell-tags {
			flex-wrap: wrap;
			justify-content: flex-end;
		}
	}
</style>
