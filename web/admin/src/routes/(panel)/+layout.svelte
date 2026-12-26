<script lang="ts">
	import { untrack, type Snippet } from 'svelte';
	import { invalidate } from '$app/navigation';
	import { COOKIES } from '#lib/brand.js';
	import { ADMIN_DEPENDENCY } from '#lib/constants.js';
	import { rememberChoice } from '#lib/utils/cookies.js';
	import * as Sidebar from '#lib/components/shadcn/sidebar/index.js';
	import AppHeader from '#lib/components/layout/AppHeader.svelte';
	import AppSidebar from '#lib/components/layout/Sidebar.svelte';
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

<Sidebar.Provider
	open={!shell.collapsed}
	onOpenChange={(open) => {
		if (open === shell.collapsed) shell.toggle();
	}}
	class="flex-col"
>
	<AppHeader admin={data.admin} />

	<!-- Below the fixed header, --header-height tall. -->
	<div class="flex flex-1 pt-(--header-height)">
		<AppSidebar />

		<Sidebar.Inset class="min-w-0">
			<div class="content">
				{@render children()}
			</div>
		</Sidebar.Inset>
	</div>
</Sidebar.Provider>

<style>
	.content {
		box-sizing: border-box;
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
		width: 100%;
		min-width: 0;
		max-width: calc(var(--content-max-width) + var(--page-gutter) * 2);
		margin-inline: auto;
		padding: var(--space-5) var(--page-gutter) var(--space-6);
	}
</style>
