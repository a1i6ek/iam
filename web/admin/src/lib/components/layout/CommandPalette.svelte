<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import { Command } from 'bits-ui';
	import type { IconName } from '#lib/components/ui/index.js';
	import type { Admin } from '#lib/api/index.js';
	import { Kbd } from '#lib/components/ui/index.js';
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
	let input = $state<HTMLInputElement | null>(null);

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

	function onWindowKeydown(event: KeyboardEvent) {
		const slash =
			event.key === '/' &&
			!event.metaKey &&
			!event.ctrlKey &&
			!event.altKey &&
			!typing(event.target);
		const commandK = event.key.toLowerCase() === 'k' && (event.metaKey || event.ctrlKey);

		if (!slash && !commandK) return;

		event.preventDefault();
		input?.focus();
		open = true;
	}

	function close() {
		open = false;
		query = '';
	}

	function onFieldKeydown(event: KeyboardEvent) {
		if (event.key === 'Escape') {
			event.preventDefault();
			close();
			input?.blur();
		} else if (!open && (event.key === 'ArrowDown' || event.key === 'ArrowUp')) {
			open = true;
		}
	}

	async function run(command: PageCommand | undefined) {
		if (!command) return;

		close();
		input?.blur();

		// Already resolved, back where the list was built from the routes
		// themselves — by here it is an address, not a route to look up.
		// eslint-disable-next-line svelte/no-navigation-without-resolve
		await goto(command.href);
	}
</script>

<svelte:window onkeydown={onWindowKeydown} />

<!-- The search is the field itself: what matches opens under it, never a
     dialog over the page. -->
<Command.Root
	filter={match}
	shouldFilter
	loop
	label="Search the admin panel"
	class="relative w-full max-w-md min-w-0"
	onfocusout={(event: FocusEvent) => {
		const next = event.relatedTarget;
		if (!(next instanceof Node) || !(event.currentTarget as HTMLElement).contains(next)) close();
	}}
>
	<div
		class={[
			'border-input bg-muted/40 text-muted-foreground dark:bg-input/30 flex h-8 w-full items-center gap-2 rounded-full border pr-1.5 pl-3 text-sm transition-colors',
			'focus-within:border-ring focus-within:ring-ring/50 focus-within:bg-background hover:bg-muted dark:hover:bg-input/50 focus-within:ring-3'
		]}
	>
		<i class="ri-search-line flex-none text-base leading-none" aria-hidden="true"></i>
		<Command.Input
			bind:ref={input}
			bind:value={query}
			placeholder="Search pages…"
			aria-keyshortcuts="/ Control+K Meta+K"
			class="text-foreground placeholder:text-muted-foreground h-full min-w-0 flex-1 bg-transparent outline-none"
			onfocus={() => (open = true)}
			oninput={() => (open = true)}
			onkeydown={onFieldKeydown}
		/>
		{#if !open}<span class="hidden flex-none sm:flex" aria-hidden="true"><Kbd>/</Kbd></span>{/if}
	</div>

	<div
		class={[
			'bg-popover text-popover-foreground ring-foreground/10 absolute inset-x-0 top-[calc(100%+6px)] z-50 overflow-hidden rounded-xl shadow-lg ring-1',
			!open && 'hidden'
		]}
	>
		<Command.List class="max-h-[min(24rem,70svh)] overflow-y-auto p-1">
			<Command.Viewport>
				<Command.Empty class="text-muted-foreground px-3 py-6 text-center text-sm">
					Nothing matches “{query}”.
				</Command.Empty>
				{#each groups as group (group.name)}
					<Command.Group class="py-1">
						<Command.GroupHeading class="text-muted-foreground px-2 py-1.5 text-xs font-medium">
							{group.name}
						</Command.GroupHeading>
						<Command.GroupItems>
							{#each group.items as command (command.id)}
								<Command.Item
									value={command.label}
									onSelect={() => void run(command)}
									class="data-selected:bg-muted data-selected:text-foreground flex h-8 cursor-pointer items-center gap-2 rounded-full px-2.5 text-sm outline-none select-none"
								>
									<i
										class="{command.icon} text-muted-foreground text-base leading-none"
										aria-hidden="true"
									></i>
									{command.label}
								</Command.Item>
							{/each}
						</Command.GroupItems>
					</Command.Group>
				{/each}
			</Command.Viewport>
		</Command.List>
		<div class="text-muted-foreground flex items-center gap-3 border-t px-3 py-2 text-xs">
			<span class="inline-flex items-center gap-1"><Kbd>↑</Kbd><Kbd>↓</Kbd> to move</span>
			<span class="inline-flex items-center gap-1"><Kbd>↵</Kbd> to open</span>
			<span class="inline-flex items-center gap-1"><Kbd>esc</Kbd> to close</span>
		</div>
	</div>
</Command.Root>
