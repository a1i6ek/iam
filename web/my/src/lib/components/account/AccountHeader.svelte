<script lang="ts">
	import { resolve } from '$app/paths';
	import type { PublicLanguage, User } from '#lib/api/index.js';
	import { useTranslator } from '#lib/i18n/index.js';
	import { BRAND } from '#lib/brand.js';
	import BrandLogo from '../layout/BrandLogo.svelte';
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

<!-- The account's header, fixed along the top and across the whole window:
     the logo, the settings search after it, and at the far end the language
     and the theme as icon buttons beside the account menu. -->
<header>
	<div class="bar">
		<a class="home" href={resolve('')} aria-label={t('account.your_account')}>
			<BrandLogo height={30} label={BRAND.company} />
		</a>

		<HeaderSearch />

		<div class="end">
			<LanguageMenu {languages} current={language} />
			<ThemeToggle />
			<span class="divider" aria-hidden="true"></span>
			<AccountMenu {user} />
		</div>
	</div>
</header>

<style>
	header {
		position: fixed;
		top: 0;
		right: 0;
		left: 0;
		z-index: 20;
		padding: env(safe-area-inset-top) env(safe-area-inset-right) 0 env(safe-area-inset-left);
		border-bottom: var(--vk-border-width) solid var(--color-border);
		background: var(--color-header);
	}

	/* Across the window: the logo and the search at the start, the menus
	   at the end. */
	.bar {
		display: flex;
		align-items: center;
		gap: var(--space-3);
		width: 100%;
		height: var(--bar-height);
		padding: 0 var(--space-4);
	}

	/* On a phone the search is an icon, beside the menus at the end. */
	.bar > :global(.search) {
		justify-content: flex-end;
	}

	.home {
		display: flex;
		flex: none;
		align-items: center;
		border-radius: var(--radius-xs);
		color: var(--color-text);
		text-decoration: none;
		transition: opacity var(--speed);
	}

	.home:hover {
		opacity: 0.72;
	}

	.home:focus-visible {
		outline: var(--nudge-2) solid var(--color-focus);
		outline-offset: var(--space-1);
	}

	.end {
		display: flex;
		flex: none;
		align-items: center;
		gap: var(--nudge-2);
	}

	.divider {
		width: var(--vk-border-width);
		height: 20px;
		margin: 0 var(--space-1);
		background: var(--color-border);
	}

	/* From 768 wide the field stands after the logo, as wide as a search
	   needs, the menus pushed to the end. */
	@media (min-width: 48rem) {
		.bar {
			gap: var(--space-4);
			padding: 0 var(--space-6);
		}

		/* A little wider while it is being typed in, for longer words. */
		.bar > :global(.search) {
			flex: 0 1 20rem;
			margin-left: var(--space-4);
			transition: flex-basis var(--speed) var(--ease-platform);
		}

		.bar > :global(.search:focus-within) {
			flex-basis: 26rem;
		}

		.end {
			margin-left: auto;
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.bar > :global(.search) {
			transition: none;
		}
	}
</style>
