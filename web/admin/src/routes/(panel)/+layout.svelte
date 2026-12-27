<script lang="ts">
	import { untrack, type Snippet } from 'svelte';
	import { invalidate } from '$app/navigation';
	import { COOKIES } from '#lib/brand.js';
	import { ADMIN_DEPENDENCY } from '#lib/constants.js';
	import { rememberChoice } from '#lib/utils/cookies.js';
	import AppHeader from '#lib/components/layout/AppHeader.svelte';
	import Sidebar from '#lib/components/layout/Sidebar.svelte';
	import { provideShell } from '#lib/state/shell.svelte.js';
	import type { LayoutData } from './$types';

	let { data, children }: { data: LayoutData; children: Snippet } = $props();

	const shell = provideShell(
		untrack(() => data.sidebar),
		untrack(() => data.closedGroups)
	);

	$effect(() => {
		const zone = Intl.DateTimeFormat().resolvedOptions().timeZone;
		if (!zone || untrack(() => data.timeZone) === zone) return;

		rememberChoice(COOKIES.timeZone, zone);
		void invalidate(ADMIN_DEPENDENCY);
	});
</script>

<AppHeader admin={data.admin} />

<div class="shell" class:mini={shell.collapsed}>
	<Sidebar />

	<main>
		<div class="content" data-ground="page">
			{@render children()}
		</div>
	</main>
</div>

<style>
	/* The header and the sidebar are fixed: the page keeps clear of both. */
	.shell {
		padding-top: calc(var(--bar-height) + env(safe-area-inset-top));
		transition: padding-left var(--speed-slow) var(--ease-platform);
	}

	@media (min-width: 48rem) {
		.shell {
			padding-left: var(--sidebar-width);
		}

		.shell.mini {
			padding-left: var(--sidebar-width-mini);
		}
	}

	.content {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
		width: 100%;
		min-width: 0;
		max-width: var(--content-max-width);
		min-height: calc(100dvh - var(--bar-height));
		margin-inline: auto;
		padding: var(--space-5) var(--page-gutter) var(--space-6);
	}
</style>
