<script module lang="ts">
	import type { IconName } from '../lib/icon';
	import type { FieldLook } from './FieldBox.svelte';

	export type SelectProps = {
		label: string;
		look?: Extract<FieldLook, 'default' | 'none' | 'inline'>;
		options: readonly (string | SelectOption)[];
		placeholder?: string;
		icon?: IconName;
		size?: 'md' | 'sm';
		hint?: string;
		error?: string;
		required?: boolean;
		disabled?: boolean;
		readonly?: boolean;
		clearable?: boolean;
		busy?: boolean;
		name?: string;
		id?: string;
	};
</script>

<script lang="ts">
	/* What Select and MultiSelect share: the box, its list and the keyboard. */
	import { tick } from 'svelte';
	import { anchored } from '../lib/anchor';
	import { useLabels } from '../lib/labels';
	import { optionsOf, type SelectOption } from '../lib/select';
	import FieldBox from './FieldBox.svelte';

	type Props = SelectProps & {
		values: string[];
		multiple?: boolean;
		onpick: (values: string[]) => void;
	};

	let {
		label,
		look = 'default',
		options,
		placeholder,
		icon,
		size = 'md',
		hint,
		error,
		required = false,
		disabled = false,
		readonly = false,
		clearable = false,
		busy = false,
		name,
		id,
		values,
		multiple = false,
		onpick
	}: Props = $props();

	const labels = useLabels();
	const uid = $props.id();
	const triggerId = $derived(id ?? `select-${uid}`);
	const noteId = $derived(`${triggerId}-note`);
	const listId = `select-list-${uid}`;
	const optionId = (index: number) => `select-option-${uid}-${index}`;

	let root = $state<HTMLDivElement>();
	let trigger = $state<HTMLButtonElement>();
	let list = $state<HTMLUListElement>();
	let open = $state(false);
	let active = $state(-1);

	const items = $derived(optionsOf(options));
	const nameOf = (item: SelectOption) => item.label ?? item.value;
	const selected = $derived(items.findIndex((item) => values.includes(item.value)));
	const chosen = $derived(items.filter((item) => values.includes(item.value)));
	const shown = $derived(items[selected]);
	const locked = $derived(disabled || readonly);
	const canClear = $derived(clearable && values.some((value) => value !== '') && !locked);
	const gutter = $derived(items.some((item) => item.icon));

	const inline = $derived(look === 'inline');
	const noted = $derived(look !== 'none' && Boolean(error || hint));
	const anchor = () => (inline ? trigger?.closest('.field-box') : trigger);

	/** How many options Page Up and Page Down pass. */
	const PAGE = 8;

	let typed = '';
	let typedAt = 0;

	async function show() {
		if (locked || open) return;

		active = selected >= 0 ? selected : items.findIndex((item) => !item.disabled);
		open = true;
		await tick();
		reveal();
	}

	function close(focus = true) {
		if (!open) return;

		open = false;
		typed = '';
		if (focus) trigger?.focus();
	}

	function choose(index: number) {
		const item = items[index];
		if (item?.disabled) return;

		if (multiple) {
			if (!item) return;
			onpick(
				values.includes(item.value)
					? values.filter((value) => value !== item.value)
					: items.map((each) => each.value).filter((v) => v === item.value || values.includes(v))
			);
			return;
		}

		close();
		if (item && !values.includes(item.value)) onpick([item.value]);
	}

	/** To the option, or past a disabled one, the way it was going. */
	function move(to: number, step = 1) {
		let next = Math.min(Math.max(to, 0), items.length - 1);
		while (items[next]?.disabled) next += step;
		if (!items[next]) return;
		active = next;
		reveal();
	}

	function reveal() {
		list?.querySelector(`#${CSS.escape(optionId(active))}`)?.scrollIntoView?.({ block: 'nearest' });
	}

	const typing = () => typed !== '' && Date.now() - typedAt < 700;

	/** To the next option the typed letters start, or start a word of: "bi" finds Asia/Bishkek. */
	function seek(key: string) {
		typed = typing() ? typed + key : key;
		typedAt = Date.now();

		const wanted = typed.toLocaleLowerCase();
		const from = Math.max(open ? active : selected, -1) + (typed.length > 1 ? 0 : 1);
		const order = [...items.keys()]
			.map((step) => (Math.max(from, 0) + step) % items.length)
			.filter((index) => !items[index].disabled);
		const name = (index: number) => nameOf(items[index]).toLocaleLowerCase();
		const found =
			order.find((index) => name(index).startsWith(wanted)) ??
			order.find((index) =>
				[...name(index).matchAll(/[\p{L}\p{N}]+/gu)].some((word) =>
					name(index).startsWith(wanted, word.index)
				)
			);
		if (found === undefined) return;

		if (open) move(found);
		else if (!multiple && !values.includes(items[found].value)) onpick([items[found].value]);
	}

	function keydown(event: KeyboardEvent) {
		if (locked) return;

		const letter = event.key.length === 1 && !event.metaKey && !event.ctrlKey && !event.altKey;
		if (letter && (event.key !== ' ' || typing())) {
			event.preventDefault();
			seek(event.key);
			return;
		}

		if (!open) {
			if (['ArrowDown', 'ArrowUp', 'Enter', ' '].includes(event.key)) {
				event.preventDefault();
				void show();
			} else if (event.key === 'Backspace' && canClear) {
				onpick([]);
			}
			return;
		}

		switch (event.key) {
			case 'ArrowDown':
				event.preventDefault();
				move(active + 1);
				break;
			case 'ArrowUp':
				event.preventDefault();
				move(active - 1, -1);
				break;
			case 'PageDown':
				event.preventDefault();
				move(active + PAGE, -1);
				break;
			case 'PageUp':
				event.preventDefault();
				move(active - PAGE);
				break;
			case 'Home':
				event.preventDefault();
				move(0);
				break;
			case 'End':
				event.preventDefault();
				move(items.length - 1, -1);
				break;
			case 'Enter':
			case ' ':
				event.preventDefault();
				choose(active);
				break;
			case 'Escape':
				// The list's alone: a dialog around it stays.
				event.preventDefault();
				event.stopPropagation();
				close();
				break;
			case 'Tab':
				close(false);
				break;
		}
	}

	function outside(event: PointerEvent) {
		const target = event.target as Element;
		// Pressing the label presses the box, which closes the list itself.
		const own = target.closest?.('label')?.htmlFor === triggerId;
		if (open && !own && !root?.contains(target)) close(false);
	}

	function left(event: FocusEvent) {
		const to = event.relatedTarget as Node | null;
		if (to && !root?.contains(to)) close(false);
	}
</script>

<svelte:document onpointerdown={outside} />

{#snippet box()}
	<div
		class="select"
		data-size={size}
		data-open={open || undefined}
		data-inline={inline || undefined}
		bind:this={root}
		onfocusout={left}
	>
		<button
			bind:this={trigger}
			id={triggerId}
			type="button"
			role="combobox"
			class="trigger"
			aria-label={label}
			aria-haspopup="listbox"
			aria-expanded={open}
			aria-controls={listId}
			aria-activedescendant={open && active >= 0 ? optionId(active) : undefined}
			aria-busy={busy || undefined}
			aria-invalid={error ? 'true' : undefined}
			aria-required={required || undefined}
			aria-readonly={readonly || undefined}
			aria-describedby={noted ? noteId : undefined}
			data-clearable={canClear || undefined}
			{disabled}
			onclick={() => (open ? close() : show())}
			onkeydown={keydown}
		>
			{#if look === 'none' && icon}<i class="{icon} before" aria-hidden="true"></i>{/if}
			{#if !multiple && shown?.icon}<i class="{shown.icon} before" aria-hidden="true"></i>{/if}
			<span class="value" class:empty={!shown} lang={shown?.lang}>
				{shown ? nameOf(shown) : (placeholder ?? labels.choose)}
				{#if chosen.length > 1}<span class="more">+{chosen.length - 1}</span>{/if}
			</span>
			<i class="ri-arrow-down-s-line chevron" aria-hidden="true"></i>
		</button>

		{#if canClear}
			<button
				type="button"
				class="clear"
				aria-label="{labels.clear}: {label}"
				onclick={() => {
					onpick([]);
					trigger?.focus();
				}}
			>
				<i class="ri-close-circle-fill" aria-hidden="true"></i>
			</button>
		{/if}

		{#if name}
			{#each multiple ? values : [values[0] ?? ''] as value (value)}
				<input type="hidden" {name} {value} {disabled} />
			{/each}
		{/if}

		<ul
			bind:this={list}
			id={listId}
			class="popover list"
			data-ground="card"
			role="listbox"
			aria-label={label}
			aria-multiselectable={multiple || undefined}
			hidden={!open}
			{@attach open && anchored(anchor, { match: 160, onaway: () => close(false) })}
		>
			{#if open}
				{#each items as item, index (item.value)}
					{@const picked = values.includes(item.value)}
					<!-- svelte-ignore a11y_click_events_have_key_events -->
					<li
						id={optionId(index)}
						role="option"
						aria-selected={picked}
						aria-disabled={item.disabled || undefined}
						data-active={index === active || undefined}
						lang={item.lang}
						onpointermove={() => !item.disabled && (active = index)}
						onpointerdown={(event) => event.preventDefault()}
						onclick={() => choose(index)}
					>
						{#if gutter}<i class="{item.icon ?? ''} before" aria-hidden="true"></i>{/if}
						<span class="names">
							<span class="label">{nameOf(item)}</span>
							{#if item.description}<span class="hint">{item.description}</span>{/if}
						</span>
						{#if picked}<i class="ri-check-line tick" aria-hidden="true"></i>{/if}
					</li>
				{:else}
					<li class="none" role="presentation">{labels.nothingToChoose}</li>
				{/each}
			{/if}
		</ul>
	</div>
{/snippet}

{#if look === 'none'}
	{@render box()}
{:else}
	<FieldBox
		for={triggerId}
		{label}
		{look}
		{icon}
		{required}
		{hint}
		{error}
		{noteId}
		invalid={Boolean(error)}
		{disabled}
		{readonly}
	>
		{@render box()}
	</FieldBox>
{/if}

<style>
	.select {
		position: relative;
		display: inline-flex;
		min-width: 0;
	}

	.trigger {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		width: 100%;
		height: var(--field-height);
		margin: 0;
		padding: 0 var(--space-2) 0 var(--space-3);
		border: var(--vk-border-width) solid var(--vk-field-line);
		border-radius: var(--radius-field);
		background: var(--fill-field);
		color: var(--color-text);
		font: var(--font-field);
		text-align: start;
		cursor: pointer;
		outline: none;
		transition:
			border-color var(--speed),
			background-color var(--speed);
	}

	.select[data-size='sm'] .trigger {
		height: var(--control-height);
		font: var(--font-body-sm);
	}

	.trigger:hover {
		border-color: var(--vk-field-line-hover);
		background: var(--fill-field-hover);
	}

	.trigger:focus-visible,
	.select[data-open] .trigger {
		border-color: var(--vk-stroke-accent);
	}

	.trigger[aria-invalid='true'] {
		border-color: var(--vk-stroke-negative);
		background: var(--vk-danger-soft);
	}

	.trigger:disabled {
		cursor: not-allowed;
		opacity: 0.52;
	}

	:global(.field-root[data-disabled]) .trigger:disabled {
		opacity: 1;
	}

	.trigger[aria-readonly='true'] {
		border-color: var(--vk-field-line);
		color: var(--color-text-hint);
		cursor: default;
	}

	.trigger[aria-readonly='true'] .chevron {
		display: none;
	}

	.trigger[aria-busy='true'] {
		cursor: progress;
	}

	.value {
		flex: 1;
		overflow: hidden;
		white-space: nowrap;
		text-overflow: ellipsis;
	}

	.empty {
		color: var(--color-text-hint);
	}

	.more {
		color: var(--color-text-hint);
	}

	.trigger[data-clearable] .value {
		padding-right: var(--space-5);
	}

	/* A filter's box is the field's: the select inside it has none. */
	.select[data-inline] {
		flex: 1;
		height: 100%;
	}

	.select[data-inline] .trigger {
		height: 100%;
		padding: 0 var(--space-2) 0 var(--nudge-6);
		border: 0;
		background: none;
		font: var(--font-button-md);
	}

	.clear {
		position: absolute;
		top: 50%;
		right: var(--space-6);
		display: grid;
		place-items: center;
		width: 24px;
		height: 24px;
		padding: 0;
		border: 0;
		border-radius: var(--radius-round);
		background: none;
		color: var(--vk-icon-secondary);
		cursor: pointer;
		transform: translateY(-50%);
	}

	.clear:hover {
		color: var(--color-text-hint);
	}

	.before,
	.chevron,
	.tick {
		display: flex;
		flex: none;
		font-size: var(--field-icon-sm);
		line-height: 1;
	}

	.before,
	.chevron {
		color: var(--vk-icon-secondary);
	}

	li .before {
		min-width: var(--field-icon-sm);
	}

	.chevron {
		transition: transform var(--speed);
	}

	.select[data-open] .chevron {
		transform: rotate(180deg);
	}

	.list {
		display: flex;
		flex-direction: column;
		max-height: min(20rem, 60dvh);
		padding: var(--space-1) 0;
		list-style: none;
	}

	li {
		display: flex;
		flex: none;
		align-items: center;
		gap: var(--space-2);
		min-height: var(--field-height);
		padding: var(--space-2) var(--space-3);
		color: var(--color-text);
		font: var(--font-body-lg);
		cursor: pointer;
		user-select: none;
	}

	li[data-active] {
		background: var(--vk-hover);
	}

	li[aria-disabled='true'] {
		opacity: 0.52;
		cursor: not-allowed;
	}

	.none {
		color: var(--color-text-hint);
		cursor: default;
	}

	.names {
		display: flex;
		flex: 1;
		flex-direction: column;
		min-width: 0;
	}

	.label {
		overflow-wrap: anywhere;
	}

	.hint {
		color: var(--color-text-hint);
		font: var(--font-caption);
	}

	.tick {
		color: var(--vk-stroke-accent);
		font-size: var(--icon-md);
	}
</style>
