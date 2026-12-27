<script lang="ts">
	import type { IconName } from '#lib/ui/index.js';

	type Item = {
		label: string;
		value: number;
		detail?: string;
		icon: IconName;
		href?: string;
	};

	type Props = { items: Item[] };

	let { items }: Props = $props();
</script>

<!-- eslint-disable svelte/no-navigation-without-resolve -- the caller resolves every address -->

<ul>
	{#each items as item (item.label)}
		{#snippet body()}
			<span class="label"><i class={item.icon} aria-hidden="true"></i>{item.label}</span>
			<span class="figure">
				<strong>{item.value.toLocaleString('en')}</strong>
				{#if item.detail}<span class="detail">{item.detail}</span>{/if}
			</span>
		{/snippet}
		<li>
			{#if item.href}
				<a class="item" href={item.href}>{@render body()}</a>
			{:else}
				<div class="item">{@render body()}</div>
			{/if}
		</li>
	{/each}
</ul>

<style>
	ul {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: var(--space-2);
		margin: 0;
		padding: 0;
		list-style: none;
	}

	li {
		min-width: 0;
	}

	li:last-child:nth-child(odd) {
		grid-column: 1 / -1;
	}

	.item {
		display: flex;
		flex-direction: column;
		gap: var(--nudge-2);
		padding: var(--space-2) var(--space-3);
		border-radius: var(--radius-lg);
		background: var(--color-well);
		color: inherit;
		text-decoration: none;
	}

	a.item:hover {
		background: linear-gradient(var(--vk-hover), var(--vk-hover)) var(--color-well);
		text-decoration: none;
	}

	.label {
		display: flex;
		align-items: center;
		gap: var(--nudge-6);
		color: var(--color-text-hint);
		font: var(--font-caption);
	}

	.figure {
		display: flex;
		align-items: baseline;
		gap: var(--nudge-6);
	}

	strong {
		font: var(--font-heading-md);
		font-variant-numeric: tabular-nums;
	}

	.detail {
		overflow: hidden;
		color: var(--color-text-hint);
		font: var(--font-caption);
		text-overflow: ellipsis;
		white-space: nowrap;
	}
</style>
