<script lang="ts">
	/** How many there are, and a link to them where there is somewhere to go. */
	type Props = {
		count: number;
		href?: string;
	};

	let { count, href }: Props = $props();

	const words = $derived(count.toLocaleString('en'));
</script>

{#if href && count > 0}
	<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- the caller resolves it -->
	<a {href} onclick={(event) => event.stopPropagation()}>{words}</a>
{:else}
	<span class:zero={count === 0}>{words}</span>
{/if}

<style>
	a {
		color: var(--color-text);
		text-decoration-color: var(--color-border-strong);
	}

	a:hover {
		text-decoration-color: currentcolor;
	}

	.zero {
		color: var(--color-text-hint);
	}
</style>
