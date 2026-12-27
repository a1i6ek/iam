<script module lang="ts">
	import type { IconName } from '../lib/icon';

	export type SearchMatch = {
		title: string;
		where: string;
		icon: IconName;
	};
</script>

<script lang="ts" generics="Match extends SearchMatch">
	import { tick } from 'svelte';
	import { useLabels } from '../lib/labels';
	import IconButton from './IconButton.svelte';
	import Kbd from './Kbd.svelte';

	type Props = {
		label: string;
		placeholder: string;
		/** Said where nothing matches. */
		empty: string;
		/** What matches the words typed, best first. */
		search: (query: string) => Match[];
		/** Shows what `search` gives for nothing typed, as soon as it is entered. */
		suggests?: boolean;
		onselect: (match: Match) => void;
	};

	let { label, placeholder, empty, search, suggests = false, onselect }: Props = $props();

	const labels = useLabels();
	const uid = $props.id();
	const listId = `search-list-${uid}`;
	const optionId = (index: number) => `search-option-${uid}-${index}`;

	let root = $state<HTMLDivElement>();
	let input = $state<HTMLInputElement>();
	let query = $state('');
	let focused = $state(false);
	let active = $state(0);
	let expanded = $state(false);

	const matches = $derived(search(query));
	const open = $derived(focused && (suggests || query.trim() !== ''));

	$effect(() => {
		void query;
		active = 0;
	});

	function move(to: number) {
		active = to;
		document.getElementById(optionId(to))?.scrollIntoView?.({ block: 'nearest' });
	}

	function go(match: Match | undefined) {
		if (!match) return;

		query = '';
		expanded = false;
		input?.blur();
		onselect(match);
	}

	function keydown(event: KeyboardEvent) {
		switch (event.key) {
			case 'ArrowDown':
				event.preventDefault();
				if (matches.length) move((active + 1) % matches.length);
				break;
			case 'ArrowUp':
				event.preventDefault();
				if (matches.length) move((active - 1 + matches.length) % matches.length);
				break;
			case 'Enter':
				event.preventDefault();
				void go(matches[active]);
				break;
			case 'Escape':
				event.preventDefault();
				if (query) query = '';
				else collapse();
				break;
		}
	}

	async function expand() {
		expanded = true;
		await tick();
		input?.focus();
	}

	function clear() {
		query = '';
		input?.focus();
	}

	function collapse() {
		expanded = false;
		query = '';
		input?.blur();
	}

	function shortcut(event: KeyboardEvent) {
		const command = event.key.toLowerCase() === 'k' && (event.metaKey || event.ctrlKey);
		const slash = event.key === '/' && !event.metaKey && !event.ctrlKey && !event.altKey;
		if (!command && !slash) return;
		const target = event.target as HTMLElement;
		// A "/" typed in a field, or at a list to find "Asia/Bishkek", is a
		// character; and a dialog covers the page.
		const typing = 'input, textarea, select, [contenteditable="true"], [role="combobox"]';
		if (slash && target.closest(typing)) return;
		if (document.querySelector('dialog[open]')) return;

		event.preventDefault();
		void expand();
	}

	function outside(event: PointerEvent) {
		if (expanded && root && !root.contains(event.target as Node) && !query) expanded = false;
	}
</script>

<svelte:document onkeydown={shortcut} onpointerdown={outside} />

<div class="search" data-expanded={expanded || undefined} bind:this={root}>
	<div class="open">
		<IconButton icon="ri-search-line" label={labels.openSearch} onclick={expand} />
	</div>

	<div class="field" role="search" aria-label={label}>
		<i class="ri-search-line icon" aria-hidden="true"></i>
		<input
			bind:this={input}
			bind:value={query}
			type="search"
			role="combobox"
			aria-keyshortcuts="/ Control+K Meta+K"
			aria-label={label}
			aria-expanded={open}
			aria-controls={listId}
			aria-autocomplete="list"
			aria-activedescendant={open && matches.length ? optionId(active) : undefined}
			{placeholder}
			autocomplete="off"
			spellcheck={false}
			onfocus={() => (focused = true)}
			onblur={() => (focused = false)}
			onkeydown={keydown}
		/>
		{#if query}
			<button type="button" class="clear" aria-label={labels.clear} onclick={clear}>
				<i class="ri-close-circle-fill" aria-hidden="true"></i>
			</button>
		{:else}
			<span class="key" aria-hidden="true"><Kbd>/</Kbd></span>
		{/if}
		<div class="close">
			<IconButton icon="ri-close-line" label={labels.closeSearch} onclick={collapse} />
		</div>

		<ul id={listId} class="results" role="listbox" aria-label={label} hidden={!open}>
			{#each matches as match, index (match.where + match.title)}
				<!-- svelte-ignore a11y_click_events_have_key_events -->
				<li
					id={optionId(index)}
					role="option"
					aria-selected={index === active}
					onpointermove={() => (active = index)}
					onpointerdown={(event) => event.preventDefault()}
					onclick={() => go(match)}
				>
					<i class="{match.icon} result-icon" aria-hidden="true"></i>
					<span class="lines">
						<span class="title">{match.title}</span>
						<span class="where">{match.where}</span>
					</span>
				</li>
			{:else}
				<li class="empty" role="presentation">{empty}</li>
			{/each}
		</ul>
	</div>
</div>

<style>
	.search {
		position: relative;
		display: flex;
		flex: 1;
		justify-content: flex-end;
		min-width: 0;
	}

	.field {
		position: fixed;
		top: env(safe-area-inset-top);
		right: 0;
		left: 0;
		z-index: 25;
		display: none;
		align-items: center;
		height: var(--bar-height);
		padding: 0 var(--space-2) 0 var(--space-3);
		background: var(--color-header);
	}

	.search[data-expanded] .field {
		display: flex;
	}

	.icon {
		position: absolute;
		left: calc(var(--space-3) + var(--space-3));
		display: flex;
		color: var(--vk-icon-secondary);
		font-size: var(--field-icon-sm);
		pointer-events: none;
	}

	input {
		flex: 1;
		min-width: 0;
		height: var(--control-height);
		margin: 0;
		padding: 0 var(--space-6) 0 calc(var(--space-3) + var(--field-icon-sm) + var(--space-2));
		border: var(--vk-border-width) solid transparent;
		border-radius: var(--radius-field);
		background: var(--vk-field);
		color: var(--color-text);
		font: var(--font-body-sm);
		outline: none;
		appearance: none;
		transition: border-color var(--speed);
	}

	input::placeholder {
		color: var(--color-placeholder);
	}

	input::-webkit-search-cancel-button {
		display: none;
	}

	input:hover {
		border-color: var(--vk-field-line);
	}

	input:focus {
		border-color: var(--vk-stroke-accent);
		background: var(--color-surface);
	}

	.key {
		position: absolute;
		right: calc(var(--space-2) + var(--control-height) + var(--space-2));
		display: none;
		pointer-events: none;
	}

	.clear {
		position: absolute;
		right: calc(var(--space-2) + var(--control-height) + var(--space-1));
		display: grid;
		place-items: center;
		width: var(--field-icon);
		height: var(--field-icon);
		padding: 0;
		border: 0;
		border-radius: var(--radius-round);
		background: transparent;
		color: var(--vk-icon-secondary);
		font-size: var(--field-icon-sm);
		cursor: pointer;
	}

	.clear:hover {
		color: var(--color-text);
	}

	.clear:focus-visible {
		outline: var(--nudge-2) solid var(--color-focus);
	}

	.close {
		margin-left: var(--space-1);
	}

	.results {
		position: absolute;
		top: calc(100% - var(--space-1));
		right: var(--space-2);
		left: var(--space-2);
		z-index: 30;
		margin: 0;
		padding: var(--space-1);
		border: var(--vk-border-width) solid var(--vk-field-line);
		border-radius: var(--radius-xl);
		background: var(--popover-surface);
		box-shadow: var(--shadow-md);
		max-height: min(28rem, 70dvh);
		overflow-y: auto;
		overscroll-behavior: contain;
		list-style: none;
	}

	.results[hidden] {
		display: none;
	}

	li {
		display: flex;
		align-items: center;
		gap: var(--space-3);
		min-height: var(--control-height-lg);
		padding: var(--space-1) var(--space-2);
		border-radius: var(--radius-md);
		cursor: pointer;
	}

	li[aria-selected='true'] {
		background: var(--vk-hover);
	}

	.result-icon {
		display: flex;
		color: var(--vk-icon-secondary);
		font-size: var(--field-icon-sm);
	}

	.lines {
		display: flex;
		flex-direction: column;
		min-width: 0;
	}

	.title {
		color: var(--color-text);
		font: var(--font-body-sm);
	}

	.where {
		color: var(--color-text-hint);
		font: var(--font-caption);
	}

	.empty {
		min-height: auto;
		padding: var(--space-3);
		color: var(--color-text-hint);
		font: var(--font-body-sm);
		cursor: default;
	}

	@media (min-width: 48rem) {
		.open,
		.close {
			display: none;
		}

		.field {
			position: relative;
			top: auto;
			z-index: auto;
			display: flex;
			width: 100%;
			height: auto;
			padding: 0;
			background: none;
		}

		.icon {
			left: var(--space-3);
		}

		input {
			padding-right: var(--space-6);
		}

		.key {
			right: var(--space-2);
			display: block;
		}

		.clear {
			right: var(--space-2);
		}

		input:focus ~ .key {
			display: none;
		}

		.results {
			top: calc(100% + var(--space-1));
			right: 0;
			left: 0;
		}
	}
</style>
