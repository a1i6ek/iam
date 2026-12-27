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
	import { anchored, type Side } from '../lib/anchor';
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
		placeholder = '',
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
	let side = $state<Side>('bottom');
	let active = $state(-1);

	const items = $derived(optionsOf(options));
	const nameOf = (item: SelectOption) => item.label ?? item.value;
	const selected = $derived(items.findIndex((item) => values.includes(item.value)));
	const chosen = $derived(items.filter((item) => values.includes(item.value)));
	const shown = $derived(items[selected]);
	const locked = $derived(disabled || readonly);
	const canClear = $derived(clearable && values.some((value) => value !== '') && !locked);
	const gutter = $derived(items.some((item) => item.icon));

	// The list of a field hangs from its box, drawn as one with it; a filter's
	// stands apart, wide enough to read whatever its label leaves.
	const apart = $derived(look === 'inline');
	const anchor = () => (apart ? trigger?.closest('.field-box') : trigger);

	let typed = '';
	let typedAt = 0;

	async function show() {
		if (locked || open) return;

		active = Math.max(
			selected,
			items.findIndex((item) => !item.disabled)
		);
		open = true;
		await tick();
		reveal();
	}

	function close(focus = true) {
		if (!open) return;

		open = false;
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

	function seek(key: string) {
		const now = Date.now();
		typed = now - typedAt > 700 ? key : typed + key;
		typedAt = now;

		const start = open ? active : selected;
		const from = typed.length > 1 ? 0 : 1;
		const order = [...items.keys()].map(
			(step) => (Math.max(start, -from) + from + step) % items.length
		);
		const found = order.find(
			(index) =>
				!items[index].disabled &&
				nameOf(items[index]).toLocaleLowerCase().startsWith(typed.toLocaleLowerCase())
		);
		if (found === undefined) return;

		if (open) move(found);
		else if (!multiple && !values.includes(items[found].value)) onpick([items[found].value]);
	}

	function keydown(event: KeyboardEvent) {
		if (locked) return;

		if (!open) {
			if (['ArrowDown', 'ArrowUp', 'Enter', ' '].includes(event.key)) {
				event.preventDefault();
				void show();
			} else if (event.key === 'Backspace' && canClear) {
				onpick([]);
			} else if (event.key.length === 1 && !event.metaKey && !event.ctrlKey && !event.altKey) {
				seek(event.key);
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
			case 'Home':
			case 'PageUp':
				event.preventDefault();
				move(0);
				break;
			case 'End':
			case 'PageDown':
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
			default:
				if (event.key.length === 1 && !event.metaKey && !event.ctrlKey && !event.altKey) {
					seek(event.key);
				}
		}
	}

	function outside(event: PointerEvent) {
		if (open && root && !root.contains(event.target as Node)) close(false);
	}
</script>

<svelte:document onpointerdown={outside} />

{#snippet box()}
	<div
		class="select"
		data-size={size}
		data-open={open || undefined}
		data-apart={apart || undefined}
		data-side={side}
		bind:this={root}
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
			aria-describedby={error || hint ? noteId : undefined}
			data-clearable={canClear || undefined}
			{disabled}
			onclick={() => (open ? close() : show())}
			onkeydown={keydown}
		>
			{#if look === 'none' && icon}<i class="{icon} before" aria-hidden="true"></i>{/if}
			{#if !multiple && shown?.icon}<i class="{shown.icon} before" aria-hidden="true"></i>{/if}
			<span class="value" class:empty={!shown} lang={shown?.lang}>
				{shown ? nameOf(shown) : placeholder}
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
			class="list"
			data-ground="card"
			role="listbox"
			aria-label={label}
			aria-multiselectable={multiple || undefined}
			hidden={!open}
			{@attach open &&
				anchored(anchor, {
					gap: apart ? 4 : 0,
					match: apart ? 200 : 0,
					onplace: (at) => (side = at)
				})}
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

	.select[data-open]:not([data-apart]) .trigger {
		border-end-start-radius: 0;
		border-end-end-radius: 0;
	}

	.select[data-open][data-side='top']:not([data-apart]) .trigger {
		border-radius: 0 0 var(--radius-field) var(--radius-field);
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
	.select[data-apart] {
		position: static;
		height: 100%;
	}

	.select[data-apart] .trigger {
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
		position: fixed;
		inset: auto;
		z-index: 30;
		display: flex;
		flex-direction: column;
		max-height: min(20rem, 60dvh);
		margin: 0;
		padding: 0;
		overflow-y: auto;
		overscroll-behavior: contain;
		border: var(--vk-border-width) solid var(--vk-field-line);
		border-top: 0;
		border-radius: 0 0 var(--radius-field) var(--radius-field);
		background: var(--popover-surface);
		color: var(--color-text);
		box-shadow: var(--vk-shadow-raised);
		list-style: none;
		transform-origin: top center;
		animation: drop var(--speed-slow) var(--ease-platform);
	}

	.select[data-side='top'] .list {
		border-top: var(--vk-border-width) solid var(--vk-field-line);
		border-bottom: 0;
		border-radius: var(--radius-field) var(--radius-field) 0 0;
		box-shadow: var(--vk-shadow-raised-up);
		transform-origin: bottom center;
		animation-name: rise;
	}

	.select[data-apart] .list {
		padding: var(--space-1) 0;
		border: 0;
		border-radius: var(--radius-popover);
		box-shadow: var(--shadow-md);
	}

	.list[hidden] {
		display: none;
	}

	@keyframes drop {
		from {
			opacity: 0;
			transform: translateY(calc(-1 * var(--space-1)));
		}
	}

	@keyframes rise {
		from {
			opacity: 0;
			transform: translateY(var(--space-1));
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.list {
			animation: none;
		}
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
		overflow: hidden;
		white-space: nowrap;
		text-overflow: ellipsis;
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
