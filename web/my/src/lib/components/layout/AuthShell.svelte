<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { Organization, PublicLanguage } from '#lib/api/index.js';
	import SiteFooter from './SiteFooter.svelte';
	import SupportHelp from './SupportHelp.svelte';

	type Props = {
		languages: PublicLanguage[];
		language: string;
		organization?: Organization | null;
		children: Snippet;
	};

	let { languages, language, organization = null, children }: Props = $props();
</script>

<div class="shell">
	<main>
		<div class="column">
			{@render children()}
			<SupportHelp {organization} />
		</div>
	</main>

	<SiteFooter {organization} contacts={false} {languages} {language} wide />
</div>

<style>
	.shell {
		display: grid;
		grid-template-rows: 1fr auto;
		min-height: 100dvh;
		padding: env(safe-area-inset-top) env(safe-area-inset-right) 0 env(safe-area-inset-left);
		background: var(--color-body);
	}

	main {
		display: flex;
		align-items: flex-start;
		justify-content: center;
		padding: var(--space-5) var(--space-4);
	}

	.column {
		display: flex;
		flex-direction: column;
		align-items: center;
		width: 100%;
		max-width: var(--auth-width);
	}

	@media (max-width: 47.99rem) {
		.shell {
			background: var(--color-surface);
		}

		.column > :global(.card) {
			padding: var(--space-2) 0 0;
			border-radius: 0;
			background: transparent;
			box-shadow: none;
		}
	}

	@media (min-width: 48rem) {
		main {
			align-items: center;
			padding: var(--space-7) var(--space-5);
		}
	}
</style>
