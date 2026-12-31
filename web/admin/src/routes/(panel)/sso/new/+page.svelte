<script lang="ts">
	import { pageTitle } from '#lib/brand.js';
	import NewConnection from '#lib/components/sso/NewConnection.svelte';
	import type { PageData } from './$types';

	let { data }: { data: PageData } = $props();
</script>

<svelte:head><title>{pageTitle('New SSO connection')}</title></svelte:head>

<NewConnection issuer={data.issuer} />
