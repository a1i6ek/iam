<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import * as Command from '#lib/components/shadcn/command/index.js';
	import type { IconName } from '#lib/components/ui/index.js';
	import type { Admin } from '#lib/api/index.js';
	import { IconButton, Kbd } from '#lib/components/ui/index.js';
	import { visibleGroups } from './sidebar/sections';

	type PageCommand = {
		id: string;
		label: string;
		group: string;
		icon: IconName;
		href: string;
	};

	let open = $state(false);
	let query = $state('');

	const admin = $derived(page.data.admin as Admin | undefined);

	const commands = $derived<PageCommand[]>(
		visibleGroups(admin).flatMap((group) =>
			group.items.map((item) => ({
				id: item.route,
				label: item.label,
				group: group.label,
				icon: item.icon,
				href: resolve(item.route)
			}))
		)
	);

	const groups = $derived(
		commands.reduce<{ name: string; items: PageCommand[] }[]>((groups, command) => {
			const last = groups.at(-1);
			if (last?.name === command.group) last.items.push(command);
			else groups.push({ name: command.group, items: [command] });
			return groups;
		}, [])
	);

	// A page matches by its name: from the start, from a word's start, or
	// anywhere in it, in that order.
	function match(name: string, search: string): number {
		const text = name.toLowerCase();
		const query = search.trim().toLowerCase();
		if (!query) return 1;
		if (text.startsWith(query)) return 1;
		if (text.split(/\s+/).some((word) => word.startsWith(query))) return 0.8;
		return text.includes(query) ? 0.5 : 0;
	}

	function show() {
		query = '';
		open = true;
	}

	/** Whether a key pressed here is somebody typing, which a shortcut must
	    leave alone: a "/" in a search box or a redirect URI is a character. */
	function typing(target: EventTarget | null): boolean {
		if (!(target instanceof HTMLElement)) return false;

		return (
			target.isContentEditable ||
			['INPUT', 'TEXTAREA', 'SELECT'].includes(target.tagName) ||
			target.closest('[role="dialog"]') !== null
		);
	}

	function onKeydown(event: KeyboardEvent) {
		const slash =
			event.key === '/' &&
			!event.metaKey &&
			!event.ctrlKey &&
			!event.altKey &&
			!typing(event.target);
		const commandK = event.key.toLowerCase() === 'k' && (event.metaKey || event.ctrlKey);

		if (!slash && !commandK) return;

		event.preventDefault();

		if (open && commandK) open = false;
		else if (!open) show();
	}

	async function run(command: PageCommand | undefined) {
		if (!command) return;

		open = false;

		// Already resolved, back where the list was built from the routes
		// themselves — by here it is an address, not a route to look up.
		// eslint-disable-next-line svelte/no-navigation-without-resolve
		await goto(command.href);
	}
</script>

<svelte:window onkeydown={onKeydown} />

<IconButton icon="ri-search-line" label="Search (press /)" onclick={show} />

<Command.Dialog
	bind:open
	title="Search"
	description="Go to a page of the admin panel"
	class="sm:max-w-lg"
	filter={match}
>
	<Command.Input placeholder="Go to a page…" bind:value={query} />
	<Command.List class="max-h-96">
		<Command.Empty>Nothing matches “{query}”.</Command.Empty>
		{#each groups as group (group.name)}
			<Command.Group heading={group.name}>
				{#each group.items as command (command.id)}
					<Command.Item value={command.label} onSelect={() => void run(command)}>
						<i class="{command.icon} text-base leading-none" aria-hidden="true"></i>
						{command.label}
					</Command.Item>
				{/each}
			</Command.Group>
		{/each}
	</Command.List>
	<div class="text-muted-foreground flex items-center gap-3 border-t px-3 py-2 text-xs">
		<span class="inline-flex items-center gap-1"><Kbd>↑</Kbd><Kbd>↓</Kbd> to move</span>
		<span class="inline-flex items-center gap-1"><Kbd>↵</Kbd> to open</span>
		<span class="inline-flex items-center gap-1"><Kbd>esc</Kbd> to close</span>
	</div>
</Command.Dialog>
