<script lang="ts">
	import { resolve } from '$app/paths';
	import type { Admin } from '#lib/api/index.js';
	import { BRAND } from '#lib/brand.js';
	import * as Sidebar from '#lib/components/shadcn/sidebar/index.js';
	import { Separator } from '#lib/components/shadcn/separator/index.js';
	import { BrandLogo, IconButton, ThemeToggle } from '#lib/components/ui/index.js';
	import AccountMenu from './AccountMenu.svelte';
	import ApiCollectionMenu from './ApiCollectionMenu.svelte';
	import CommandPalette from './CommandPalette.svelte';

	type Props = { admin: Admin };

	let { admin }: Props = $props();

	const sidebar = Sidebar.useSidebar();
	const expanded = $derived(sidebar.isMobile ? sidebar.openMobile : sidebar.open);
</script>

<header
	class="bg-background/90 supports-backdrop-filter:bg-background/75 fixed inset-x-0 top-0 z-30 flex h-(--header-height) w-full flex-none items-center gap-2 border-b pr-3 pl-2 backdrop-blur md:pr-4"
>
	<IconButton
		icon="ri-menu-line"
		label={expanded ? 'Hide the menu' : 'Show the menu'}
		placement="right"
		{expanded}
		controls="sidebar"
		class="aria-expanded:bg-transparent hover:aria-expanded:bg-muted dark:hover:aria-expanded:bg-muted/50"
		onclick={() => sidebar.toggle()}
	/>

	<a
		class="focus-visible:ring-ring/50 flex min-w-0 items-center rounded-md outline-none focus-visible:ring-3"
		href={resolve('/(panel)')}
		aria-label="{BRAND.company}, admin panel"
	>
		<BrandLogo height={26} />
	</a>

	<div class="ml-auto flex flex-none items-center gap-1">
		<CommandPalette />
		<ApiCollectionMenu />
		<ThemeToggle variant="ghost" />
		<Separator orientation="vertical" class="mx-1 h-5!" />
		<AccountMenu {admin} />
	</div>
</header>
