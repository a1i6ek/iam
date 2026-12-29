<script lang="ts" generics="Match extends SearchMatch">
	import { useLabels } from '../lib/labels';
	import { isCommandK, opensSearch } from '../lib/shortcut';
	import Dialog from './Dialog.svelte';
	import type { SearchMatch } from './HeaderSearch.svelte';
	import IconButton from './IconButton.svelte';
	import Kbd from './Kbd.svelte';

	/** A search over the page: all there is under its headings, then what
	    matches, best first. "/" and Ctrl or Command K open it; one a page. */
	type Props = {
		open?: boolean;
		label: string;
		placeholder: string;
		/** Said where nothing matches. */
		empty: string;
		/** What matches the words typed, best first; for none, everything, those
		    of one `where` together. */
		search: (query: string) => Match[];
		onselect: (match: Match) => void;
	};

	let { open = $bindable(false), label, placeholder, empty, search, onselect }: Props = $props();

	const labels = useLabels();
	const uid = $props.id();
	const listId = `search-dialog-${uid}`;
	const optionId = (index: number) => `${listId}-${index}`;

	let input = $state<HTMLInputElement>();
	let query = $state('');
	let active = $state(0);

	const typed = $derived(query.trim());
	const matches = $derived(search(query));

	/** Each match with its place in the whole list, under its heading. */
	const sections = $derived.by(() => {
		const made: { where: string; rows: { match: Match; index: number }[] }[] = [];
		matches.forEach((match, index) => {
			const where = typed ? '' : match.where;
			if (made.at(-1)?.where !== where) made.push({ where, rows: [] });
			made.at(-1)!.rows.push({ match, index });
		});
		return made;
	});

	/** A title around the words found in it. */
	function split(title: string): [string, string, string] {
		const at = typed ? title.toLowerCase().indexOf(typed.toLowerCase()) : -1;
		if (at < 0) return [title, '', ''];
		const end = at + typed.length;
		return [title.slice(0, at), title.slice(at, end), title.slice(end)];
	}

	function move(to: number) {
		if (!matches.length) return;
		active = (to + matches.length) % matches.length;
		document.getElementById(optionId(active))?.scrollIntoView?.({ block: 'nearest' });
	}

	function go(match: Match | undefined) {
		if (!match) return;
		open = false;
		onselect(match);
	}

	function clear() {
		query = '';
		active = 0;
		input?.focus();
	}

	function keydown(event: KeyboardEvent) {
		// Enter here ends a word being composed, as in Japanese.
		if (event.isComposing) return;

		if (event.key === 'ArrowDown') move(active + 1);
		else if (event.key === 'ArrowUp') move(active - 1);
		else if (event.key === 'Enter') go(matches[active]);
		else return;

		event.preventDefault();
	}

	function shortcut(event: KeyboardEvent) {
		if (open ? !isCommandK(event) : !opensSearch(event)) return;

		event.preventDefault();
		open = !open;
	}
</script>

<svelte:document onkeydown={shortcut} />

<Dialog
	bind:open
	kind="search"
	{label}
	focus="input"
	onclose={() => {
		query = '';
		active = 0;
	}}
>
	<div class="field">
		<i class="ri-search-line" aria-hidden="true"></i>
		<input
			bind:this={input}
			bind:value={query}
			type="text"
			role="combobox"
			aria-label={label}
			aria-expanded={matches.length > 0}
			aria-controls={listId}
			aria-autocomplete="list"
			aria-activedescendant={matches.length ? optionId(active) : undefined}
			{placeholder}
			autocomplete="off"
			autocapitalize="none"
			enterkeyhint="go"
			spellcheck={false}
			oninput={() => (active = 0)}
			onkeydown={keydown}
		/>
		{#if query}
			<IconButton icon="ri-close-circle-fill" label={labels.clear} size="sm" onclick={clear} />
		{/if}
		<div class="close">
			<IconButton icon="ri-close-line" label={labels.closeSearch} onclick={() => (open = false)} />
		</div>
	</div>

	<div class="results">
		<div id={listId} role="listbox" aria-label={label}>
			{#each sections as section, at (section.where)}
				<div role="group" aria-labelledby={section.where ? `${listId}-group-${at}` : undefined}>
					{#if section.where}
						<div class="heading" id="{listId}-group-{at}" role="presentation">{section.where}</div>
					{/if}
					{#each section.rows as { match, index } (match.where + match.title)}
						{@const [before, found, after] = split(match.title)}
						<!-- The keys are the field's, which keeps the focus. -->
						<!-- svelte-ignore a11y_click_events_have_key_events -->
						<div
							class="row"
							id={optionId(index)}
							role="option"
							tabindex="-1"
							aria-selected={index === active}
							onpointermove={() => (active = index)}
							onpointerdown={(event) => event.preventDefault()}
							onclick={() => go(match)}
						>
							<i class={match.icon} aria-hidden="true"></i>
							<span class="title"
								>{before}{#if found}<mark>{found}</mark>{/if}{after}</span
							>
							{#if typed}<span class="where">{match.where}</span>{/if}
							<i class="ri-corner-down-left-line enter" aria-hidden="true"></i>
						</div>
					{/each}
				</div>
			{/each}
		</div>
		<div role="status">
			{#if !matches.length}<p class="empty">{empty}</p>{/if}
		</div>
	</div>

	<div class="keys" aria-hidden="true">
		<span><Kbd>↑</Kbd><Kbd>↓</Kbd>{labels.move}</span>
		<span><Kbd>↵</Kbd>{labels.open}</span>
		<span><Kbd>esc</Kbd>{labels.close}</span>
	</div>
</Dialog>

<style>
	.field {
		display: flex;
		flex: none;
		align-items: center;
		gap: var(--space-3);
		height: var(--bar-height);
		padding: 0 var(--space-3) 0 var(--space-4);
		border-bottom: var(--vk-border-width) solid var(--color-border);
	}

	i {
		display: flex;
		flex: none;
		color: var(--vk-icon-secondary);
		font-size: var(--field-icon-sm);
	}

	/* The whole dialog is this field's: it needs no ring of its own. */
	input {
		flex: 1;
		min-width: 0;
		height: 100%;
		margin: 0;
		padding: 0;
		border: 0;
		background: none;
		color: var(--color-text);
		font: var(--font-field);
		outline: none;
	}

	input::placeholder {
		color: var(--color-placeholder);
	}

	.results {
		flex: 1;
		min-height: 0;
		padding: var(--space-2);
		overflow-y: auto;
		overscroll-behavior: contain;
		scroll-padding: var(--space-2);
	}

	.heading {
		padding: var(--space-2) var(--space-2) var(--space-1);
		color: var(--color-text-hint);
		font: var(--font-caption);
	}

	.row {
		display: flex;
		align-items: center;
		gap: var(--space-3);
		min-height: var(--control-height-lg);
		padding: var(--space-1) var(--space-2);
		border-radius: var(--radius-md);
		cursor: pointer;
	}

	.row[aria-selected='true'] {
		background: var(--vk-hover);
	}

	.title {
		flex: 1;
		min-width: 0;
		overflow: hidden;
		color: var(--color-text);
		font: var(--font-body);
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	mark {
		background: none;
		color: var(--vk-info-text);
		font-weight: var(--font-weight-medium);
	}

	.where {
		flex: none;
		color: var(--color-text-hint);
		font: var(--font-caption);
	}

	.enter {
		font-size: var(--icon-md);
		visibility: hidden;
	}

	.row[aria-selected='true'] .enter {
		visibility: visible;
	}

	.empty {
		margin: 0;
		padding: var(--space-6) var(--space-4);
		color: var(--color-text-hint);
		font: var(--font-body);
		text-align: center;
	}

	.keys {
		display: none;
		flex: none;
		gap: var(--space-4);
		padding: var(--space-2) var(--space-4);
		border-top: var(--vk-border-width) solid var(--color-border);
		color: var(--color-text-hint);
		font: var(--font-caption);
	}

	.keys span {
		display: flex;
		align-items: center;
		gap: var(--space-1);
	}

	/* With a keyboard, Escape closes it, and the keys are worth naming. */
	@media (hover: hover) and (min-width: 48rem) {
		.close {
			display: none;
		}

		.keys {
			display: flex;
		}
	}

	@media (hover: none) {
		.enter {
			display: none;
		}
	}
</style>
