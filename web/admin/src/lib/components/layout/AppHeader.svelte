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
	class="bg-background/90 supports-backdrop-filter:bg-background/75 sticky top-0 z-20 flex h-14 w-full flex-none items-center gap-2 border-b px-3 backdrop-blur md:px-4"
>
	<IconButton
		icon="ri-side-bar-line"
		label="Menu"
		placement="right"
		{expanded}
		controls="sidebar"
		onclick={() => sidebar.toggle()}
	/>

	<a
		class="hover:bg-accent focus-visible:ring-ring/50 flex min-w-0 items-center rounded-md p-1 outline-none focus-visible:ring-3"
		href={resolve('/(panel)')}
		aria-label="{BRAND.company}, admin panel"
	>
		<BrandLogo height={26} />
	</a>

	<div class="ml-auto flex flex-none items-center gap-1">
		<CommandPalette />
		<ApiCollectionMenu />
		<ThemeToggle variant="ghost" />
		<Separator orientation="vertical" class="mx-1 h-5! md:mx-2" />
		<AccountMenu {admin} />
	</div>
</header>
