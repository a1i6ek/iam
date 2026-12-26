<script lang="ts">
	import { BRAND } from '#lib/brand.js';
	import { pageTitle } from '#lib/utils/title.js';

	let { name }: { name: string } = $props();

	const title = $derived(pageTitle(name, BRAND.company));
</script>

<svelte:head>
	<title>{title}</title>
</svelte:head>
