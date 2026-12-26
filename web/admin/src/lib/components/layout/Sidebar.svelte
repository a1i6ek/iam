<script lang="ts">
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import type { Admin } from '#lib/api/index.js';
	import * as Collapsible from '#lib/components/shadcn/collapsible/index.js';
	import * as Sidebar from '#lib/components/shadcn/sidebar/index.js';
	import { useShell } from '#lib/state/shell.svelte.js';
	import { currentIcon, isCurrentSection, visibleGroups } from './sidebar/sections';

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

<Sidebar.Root
	id="sidebar"
	collapsible="icon"
	class="top-14 h-[calc(100svh-3.5rem)]"
	aria-label="Sections"
>
	<Sidebar.Content class="gap-0 py-1">
		{#each groups as group (group.id)}
			{@const holdsCurrent = group.items.some((item) =>
				isCurrentSection(item.route, page.route.id)
			)}
			<Collapsible.Root
				open={iconsOnly || shell.isOpen(group.id)}
				onOpenChange={() => shell.toggleGroup(group.id)}
				class="group/collapsible"
			>
				<Sidebar.Group class="py-1">
					<Sidebar.GroupLabel class="text-muted-foreground hover:text-sidebar-foreground">
						{#snippet child({ props })}
							<Collapsible.Trigger {...props}>
								<span class="truncate">{group.label}</span>
								{#if holdsCurrent && !shell.isOpen(group.id)}
									<span
										class="bg-sidebar-primary ml-1.5 size-1.5 flex-none rounded-full"
										aria-label="Holds the page you are on"
									></span>
								{/if}
								<i
									class="ri-arrow-down-s-line ml-auto text-sm leading-none transition-transform group-data-[state=closed]/collapsible:-rotate-90"
									aria-hidden="true"
								></i>
							</Collapsible.Trigger>
						{/snippet}
					</Sidebar.GroupLabel>
					<Collapsible.Content>
						<Sidebar.GroupContent>
							<Sidebar.Menu>
								{#each group.items as item (item.route)}
									{@const current = isCurrentSection(item.route, page.route.id)}
									<Sidebar.MenuItem>
										<Sidebar.MenuButton
											isActive={current}
											tooltipContent={iconsOnly ? item.label : undefined}
										>
											{#snippet child({ props })}
												<a
													{...props}
													href={resolve(item.route)}
													aria-current={current ? 'page' : undefined}
												>
													<i
														class="{current
															? currentIcon(item.icon)
															: item.icon} text-base leading-none"
														aria-hidden="true"
													></i>
													<span>{item.label}</span>
												</a>
											{/snippet}
										</Sidebar.MenuButton>
									</Sidebar.MenuItem>
								{/each}
							</Sidebar.Menu>
						</Sidebar.GroupContent>
					</Collapsible.Content>
				</Sidebar.Group>
			</Collapsible.Root>
		{/each}
	</Sidebar.Content>
	<Sidebar.Rail />
</Sidebar.Root>
