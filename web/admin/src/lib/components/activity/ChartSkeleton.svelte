<script lang="ts">
	type Props = { height?: number; columns?: number };

	let { height = 200, columns = 14 }: Props = $props();

	// A fixed outline, not random: the server and the browser draw it alike.
	const heights = [38, 52, 44, 66, 58, 72, 49, 61, 80, 55, 68, 47, 74, 63];
</script>

<div class="flex flex-col gap-3" aria-busy="true">
	<span class="sr-only">Loading the chart</span>
	<div
		class="flex items-end gap-[3%] border-b pl-9"
		style:height="{height - 26}px"
		aria-hidden="true"
	>
		{#each { length: columns }, index (index)}
			<span
				class="skeleton block max-w-6 flex-1 rounded-b-none"
				style:height="{heights[index % heights.length]}%"
			></span>
		{/each}
	</div>
	<div class="flex justify-between pl-9" aria-hidden="true">
		{#each { length: 4 }, index (index)}
			<span class="skeleton block h-2.5 w-10"></span>
		{/each}
	</div>
</div>
