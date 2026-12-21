<script lang="ts">
	import { BRAND } from '#lib/brand.js';
	import { pageTitle } from '#lib/utils/title.js';

	/** The page's <title>: its name, then the company's, so a tab reads "Sign in · Avtotet". */
	let { name }: { name: string } = $props();

	const title = $derived(pageTitle(name, BRAND.company));
</script>

<svelte:head>
	<title>{title}</title>
</svelte:head>
