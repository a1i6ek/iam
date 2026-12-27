<script lang="ts">
	import { EmptyState, List, ListItem, type IconName } from '#lib/ui/index.js';

	type Item = {
		label: string;
		detail: string;
		count: number;
		icon: IconName;
		/** How much a count above none asks of the reader. */
		tone: 'danger' | 'warning' | 'neutral';
		href?: string;
	};

	type Props = { items: Item[] };

	let { items }: Props = $props();

	const raised = $derived(items.filter((item) => item.count > 0));
</script>

{#if raised.length === 0}
	<div role="status">
		<EmptyState icon="ri-checkbox-circle-line" title="Nothing needs attention">
			No refused sign-ins, locked administrators, blocked accounts or deletions waiting.
		</EmptyState>
	</div>
{:else}
	<List look="flush">
		{#each items as item (item.label)}
			<ListItem href={item.href} title={item.label} description={item.detail}>
				{#snippet lead()}
					<span class={['mark', item.count === 0 ? 'neutral' : item.tone]} aria-hidden="true">
						<i class={item.icon}></i>
					</span>
				{/snippet}
				{#snippet end()}
					<span class="count" class:none={item.count === 0}>{item.count.toLocaleString('en')}</span>
				{/snippet}
			</ListItem>
		{/each}
	</List>
{/if}

<style>
	.mark {
		display: grid;
		place-items: center;
		width: 36px;
		height: 36px;
		border-radius: var(--radius-round);
		background: var(--color-well);
		color: var(--color-text-hint);
	}

	.danger {
		background: var(--vk-danger-soft);
		color: var(--vk-danger-text);
	}

	.warning {
		background: var(--vk-warning-soft);
		color: var(--vk-warning-text);
	}

	.count {
		font: var(--font-heading-sm);
		font-variant-numeric: tabular-nums;
	}

	.none {
		color: var(--color-text-hint);
	}
</style>
