<script lang="ts">
	import { pageTitle } from '#lib/brand.js';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
</script>

<svelte:head>
	<title>{pageTitle('Design system')}</title>
</svelte:head>

<main>
	<data.Gallery />
</main>
