<script lang="ts">
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import type { Admin } from '#lib/api/index.js';
	import * as Collapsible from '#lib/components/shadcn/collapsible/index.js';
	import * as Sidebar from '#lib/components/shadcn/sidebar/index.js';
	import { useShell } from '#lib/state/shell.svelte.js';
	import {
		currentIcon,
		isCurrentSection,
		visibleGroups,
		type SidebarGroup
	} from './sidebar/sections';

	const shell = useShell();
	const sidebar = Sidebar.useSidebar();

	const admin = $derived(page.data.admin as Admin | undefined);
	const groups = $derived(visibleGroups(admin));
	const iconsOnly = $derived(sidebar.state === 'collapsed' && !sidebar.isMobile);

	$effect(() => {
		void page.url.pathname;
		sidebar.setOpenMobile(false);
	});
</script>

{#snippet items(group: SidebarGroup)}
	<Sidebar.Menu class="gap-0.5">
		{#each group.items as item (item.route)}
			{@const current = isCurrentSection(item.route, page.route.id)}
			<Sidebar.MenuItem>
				<Sidebar.MenuButton isActive={current} tooltipContent={iconsOnly ? item.label : undefined}>
					{#snippet child({ props })}
						<a {...props} href={resolve(item.route)} aria-current={current ? 'page' : undefined}>
							<i
								class="{current ? currentIcon(item.icon) : item.icon} text-base leading-none"
								aria-hidden="true"
							></i>
							<span>{item.label}</span>
						</a>
					{/snippet}
				</Sidebar.MenuButton>
			</Sidebar.MenuItem>
		{/each}
	</Sidebar.Menu>
{/snippet}

<Sidebar.Root
	id="sidebar"
	collapsible="icon"
	class="top-(--header-height) h-[calc(100svh-var(--header-height))]"
	aria-label="Sections"
>
	<Sidebar.Content class="gap-0 py-2">
		{#each groups as group, index (group.id)}
			{#if iconsOnly}
				<!-- Icons only: no headings to fold, a rule between the groups. -->
				{#if index > 0}<Sidebar.Separator class="my-1" />{/if}
				<Sidebar.Group class="py-1" aria-label={group.label}>
					{@render items(group)}
				</Sidebar.Group>
			{:else}
				{@const holdsCurrent = group.items.some((item) =>
					isCurrentSection(item.route, page.route.id)
				)}
				{@const open = shell.isOpen(group.id)}
				<Collapsible.Root {open} onOpenChange={() => shell.toggleGroup(group.id)}>
					<Sidebar.Group class="py-1">
						<Sidebar.GroupLabel
							class="text-muted-foreground hover:text-sidebar-foreground h-7 rounded-full text-xs font-medium"
						>
							{#snippet child({ props })}
								<Collapsible.Trigger {...props}>
									<span class="truncate">{group.label}</span>
									{#if holdsCurrent && !open}
										<span
											class="bg-sidebar-primary ml-1.5 size-1.5 flex-none rounded-full"
											aria-hidden="true"
										></span>
										<span class="sr-only">, holds the page you are on</span>
									{/if}
									<i
										class={[
											'ri-arrow-down-s-line ml-auto text-sm leading-none transition-transform duration-200',
											!open && '-rotate-90'
										]}
										aria-hidden="true"
									></i>
								</Collapsible.Trigger>
							{/snippet}
						</Sidebar.GroupLabel>
						<Collapsible.Content>
							<Sidebar.GroupContent class="pt-0.5">
								{@render items(group)}
							</Sidebar.GroupContent>
						</Collapsible.Content>
					</Sidebar.Group>
				</Collapsible.Root>
			{/if}
		{/each}
	</Sidebar.Content>
	<Sidebar.Rail />
</Sidebar.Root>
