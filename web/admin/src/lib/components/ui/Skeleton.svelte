<script lang="ts">
	type Props = {
		lines?: number;
		height?: string;
		width?: string;
		round?: boolean;
	};

	let { lines = 1, height, width, round = false }: Props = $props();
</script>

{#if height}
	<span class="skeleton" data-round={round || undefined} style:height style:width aria-hidden="true"
	></span>
{:else}
	<span class="skeleton-lines" style:width aria-hidden="true">
		{#each { length: lines }, index (index)}
			<span class="skeleton" data-line></span>
		{/each}
	</span>
{/if}
