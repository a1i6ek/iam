<script lang="ts">
	import { Skeleton } from '#lib/ui/index.js';

	type Props = { height?: number; columns?: number };

	let { height = 200, columns = 14 }: Props = $props();

	// A fixed outline, not random: the server and the browser draw it alike.
	const heights = [38, 52, 44, 66, 58, 72, 49, 61, 80, 55, 68, 47, 74, 63];
</script>

<div class="chart" aria-busy="true">
	<span class="sr-only">Loading the chart</span>
	<div class="columns" style:height="{height - 26}px" aria-hidden="true">
		{#each { length: columns }, index (index)}
			<span class="column" style:height="{heights[index % heights.length]}%">
				<Skeleton height="100%" />
			</span>
		{/each}
	</div>
	<div class="days" aria-hidden="true">
		{#each { length: 4 }, index (index)}<Skeleton height="10px" width="2.5rem" />{/each}
	</div>
</div>

<style>
	.chart {
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
	}

	.columns,
	.days {
		display: flex;
		padding-left: calc(var(--space-4) * 2 + var(--space-1));
	}

	.columns {
		align-items: flex-end;
		gap: 3%;
		border-bottom: var(--vk-border-width) solid var(--color-border);
	}

	.column {
		flex: 1;
		max-width: 24px;
	}

	.days {
		justify-content: space-between;
	}
</style>
