<script lang="ts">
	/** Nothing, said in a word: "None", or "Never" for a time. */
	let { label = 'None' }: { label?: string } = $props();
</script>

<span>{label}</span>

<style>
	span {
		color: var(--color-text-hint);
	}
</style>
