<script lang="ts">
	import { beforeNavigate } from '$app/navigation';
	import { updated } from '$app/state';
	import { QueryClientProvider } from '@tanstack/svelte-query';
	import { BRAND } from '#lib/brand.js';
	import NavigationProgress from '#lib/components/layout/NavigationProgress.svelte';
	import { Toaster } from '#lib/components/ui/index.js';
	import { createQueryClient } from '#lib/query/index.js';
	import 'remixicon/fonts/remixicon.css';
	import '#lib/styles/fonts.css';
	import latinText from '#lib/assets/fonts/geist/geist-latin-wght-normal.woff2';
	import cyrillicText from '#lib/assets/fonts/geist/geist-cyrillic-wght-normal.woff2';
	import '#lib/styles/app.css';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();

	const queryClient = createQueryClient();

	beforeNavigate(({ willUnload, to }) => {
		if (updated.current && !willUnload && to?.url) location.href = to.url.href;
	});
</script>

<svelte:head>
	<link rel="preload" href={latinText} as="font" type="font/woff2" crossorigin="anonymous" />
	<link rel="preload" href={cyrillicText} as="font" type="font/woff2" crossorigin="anonymous" />
	<link rel="icon" href={BRAND.favicon} type="image/svg+xml" />
</svelte:head>

<NavigationProgress />

<QueryClientProvider client={queryClient}>
	{@render children()}
</QueryClientProvider>

<Toaster />
