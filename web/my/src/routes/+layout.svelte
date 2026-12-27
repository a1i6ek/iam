<script lang="ts">
	import { beforeNavigate } from '$app/navigation';
	import { updated } from '$app/state';
	import { BRAND } from '#lib/brand.js';
	import { NavigationProgress } from '#lib/components/layout/index.js';
	import { provideLabels, Toaster } from '#lib/ui/index.js';
	import { provideTranslator, translator } from '#lib/i18n/index.js';
	import 'remixicon/fonts/remixicon.css';
	import '#lib/styles/fonts.css';
	import latinText from '#lib/assets/fonts/inter/inter-latin-wght-normal.woff2';
	import cyrillicText from '#lib/assets/fonts/inter/inter-cyrillic-wght-normal.woff2';
	import '#lib/styles/app.css';
	import type { LayoutProps } from './$types';

	let { data, children }: LayoutProps = $props();

	const t = translator(
		() => data.messages,
		() => data.language
	);
	provideTranslator(t);
	provideLabels(() => ({
		notifications: t('toast.region'),
		dismiss: t('action.dismiss'),
		showPassword: t('field.show_password'),
		hidePassword: t('field.hide_password'),
		toLight: t('theme.to_light'),
		toDark: t('theme.to_dark'),
		clear: t('search.clear'),
		openSearch: t('search.open'),
		closeSearch: t('search.close')
	}));

	$effect(() => {
		document.documentElement.lang = data.language;
	});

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

{@render children()}

<Toaster />
