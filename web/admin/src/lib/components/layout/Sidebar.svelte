<script lang="ts">
	import { MediaQuery } from 'svelte/reactivity';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import type { Admin } from '#lib/api/index.js';
	import { useShell } from '#lib/state/shell.svelte.js';
	import { BrandLogo, Dialog, IconButton, SideNav } from '#lib/ui/index.js';
	import { currentIcon, isCurrentSection, visibleGroups } from './sidebar/sections';

	const shell = useShell();
	const wide = new MediaQuery('min-width: 48rem', true);

	const groups = $derived(
		visibleGroups(page.data.admin as Admin | undefined).map(({ id, label, items }) => ({
			id,
			label,
			closed: !shell.isOpen(id),
			items: items.map((item) => ({
				href: resolve(item.route),
				label: item.label,
				icon: item.icon,
				currentIcon: currentIcon(item.icon),
				current: isCurrentSection(item.route, page.route.id)
			}))
		}))
	);

	// The panel is for a narrow screen, until a page is chosen.
	$effect(() => {
		void page.url.pathname;
		void wide.current;
		shell.panelOpen = false;
	});
</script>

<div id="sidebar" class:mini={shell.collapsed}>
	<SideNav label="Sections" {groups} mini={shell.collapsed} ontoggle={shell.toggleGroup} />
</div>

<Dialog bind:open={shell.panelOpen} kind="drawer" side="left" label="Menu">
	<div class="head">
		<BrandLogo height={30} />
		<IconButton
			icon="ri-close-line"
			label="Close the menu"
			variant="soft"
			rounded
			onclick={() => (shell.panelOpen = false)}
		/>
	</div>
	<div class="panel">
		<SideNav label="Sections" {groups} ontoggle={shell.toggleGroup} />
	</div>
</Dialog>

<style>
	#sidebar {
		position: fixed;
		top: calc(var(--bar-height) + env(safe-area-inset-top));
		bottom: 0;
		left: 0;
		z-index: 10;
		width: var(--sidebar-width);
		overflow: hidden;
		border-right: var(--vk-border-width) solid var(--color-border);
		background: var(--color-surface);
		transition: width var(--speed-slow) var(--ease-platform);
	}

	#sidebar.mini {
		width: var(--sidebar-width-mini);
	}

	.head {
		display: flex;
		flex: none;
		align-items: center;
		justify-content: space-between;
		height: calc(var(--bar-height) + env(safe-area-inset-top));
		padding: env(safe-area-inset-top) var(--space-3) 0 var(--space-4);
		border-bottom: var(--vk-border-width) solid var(--color-border);
	}

	.panel {
		flex: 1;
		min-height: 0;
		padding-bottom: env(safe-area-inset-bottom);
	}

	@media (max-width: 47.99rem) {
		#sidebar {
			display: none;
		}
	}

	@media (prefers-reduced-motion: reduce) {
		#sidebar {
			transition: none;
		}
	}
</style>
