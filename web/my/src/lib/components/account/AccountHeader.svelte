<script lang="ts">
	import { AppBar } from '#lib/ui/index.js';
	import { resolve } from '$app/paths';
	import type { PublicLanguage, User } from '#lib/api/index.js';
	import { useTranslator } from '#lib/i18n/index.js';
	import { LanguageMenu, ThemeToggle } from '../layout/index.js';
	import AccountMenu from './AccountMenu.svelte';
	import HeaderSearch from './HeaderSearch.svelte';

	type Props = {
		user: User;
		languages: PublicLanguage[];
		language: string;
	};

	let { user, languages, language }: Props = $props();

	const t = useTranslator();
</script>

<AppBar home={resolve('')} homeLabel={t('account.your_account')}>
	{#snippet search()}<HeaderSearch />{/snippet}

	{#snippet end()}
		<LanguageMenu {languages} current={language} />
		<ThemeToggle />
		<span class="divider" aria-hidden="true"></span>
		<AccountMenu {user} />
	{/snippet}
</AppBar>

<style>
	.divider {
		width: var(--vk-border-width);
		height: 20px;
		margin: 0 var(--space-1);
		background: var(--color-border);
	}
</style>
