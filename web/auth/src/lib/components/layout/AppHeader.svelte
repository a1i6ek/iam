<script lang="ts">
	import { AppBar } from '#lib/ui/index.js';
	import { resolve } from '$app/paths';
	import type { PublicLanguage } from '#lib/api/index.js';
	import { useTranslator } from '#lib/i18n/index.js';
	import { BRAND } from '#lib/brand.js';
	import LanguageMenu from './LanguageMenu.svelte';
	import ThemeToggle from './ThemeToggle.svelte';

	type Props = {
		languages: PublicLanguage[];
		language: string;
	};

	let { languages, language }: Props = $props();

	const t = useTranslator();
</script>

<AppBar home={resolve('/')} homeLabel={t('shell.home', { name: BRAND.company })}>
	{#snippet end()}
		<LanguageMenu {languages} current={language} />
		<ThemeToggle />
	{/snippet}
</AppBar>
