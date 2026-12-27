<script lang="ts">
	import { tick } from 'svelte';
	import { anchored } from '../lib/anchor';
	import { formatDay, isDay, parseDay, within } from '../lib/date';
	import type { IconName } from '../lib/icon';
	import { useLabels } from '../lib/labels';
	import Calendar from './Calendar.svelte';
	import FieldBox, { type FieldLook } from './FieldBox.svelte';

	type Props = {
		label: string;
		look?: Extract<FieldLook, 'default' | 'inline'>;
		/** A day, "2026-12-27", or none. */
		value: string;
		min?: string;
		max?: string;
		icon?: IconName;
		hint?: string;
		error?: string;
		required?: boolean;
		disabled?: boolean;
		readonly?: boolean;
		clearable?: boolean;
		name?: string;
		id?: string;
		onchange?: (value: string) => void;
	};

	let {
		label,
		look = 'default',
		value = $bindable(''),
		min,
		max,
		icon,
		hint,
		error,
		required = false,
		disabled = false,
		readonly = false,
		clearable = false,
		name,
		id,
		onchange
	}: Props = $props();

	const labels = useLabels();
	const uid = $props.id();
	const inputId = $derived(id ?? `date-${uid}`);
	const noteId = $derived(`${inputId}-note`);
	const canClear = $derived(clearable && value !== '' && !disabled && !readonly);

	let root = $state<HTMLDivElement>();
	let button = $state<HTMLButtonElement>();
	let popup = $state<HTMLDivElement>();
	let open = $state(false);
	let typed = $state<string | undefined>();
	const text = $derived(typed ?? (isDay(value) ? formatDay(value) : ''));

	function set(next: string) {
		typed = undefined;
		if (next === value) return;
		value = next;
		onchange?.(next);
	}

	// A typed day is taken when it is whole and allowed, else the field goes
	// back to the day it held.
	function commit() {
		if (typed === undefined) return;
		if (typed.trim() === '') return set(required && !clearable ? value : '');
		const day = parseDay(typed);
		set(day && within(day, min, max) ? day : value);
	}

	async function toggle() {
		open = !open;
		if (!open) return;
		await tick();
		popup?.querySelector<HTMLElement>('td button[tabindex="0"]')?.focus();
	}

	function close() {
		open = false;
		button?.focus();
	}

	function outside(event: PointerEvent) {
		if (open && root && !root.contains(event.target as Node)) open = false;
	}
</script>

<svelte:document onpointerdown={outside} />

<FieldBox
	for={inputId}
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
	<div class="date" bind:this={root}>
		<input
			id={inputId}
			data-part="input"
			data-clearable={canClear || undefined}
			value={text}
			placeholder="dd/mm/yyyy"
			autocomplete="off"
			inputmode="numeric"
			aria-invalid={error ? 'true' : undefined}
			aria-describedby={error || hint ? noteId : undefined}
			{required}
			{disabled}
			{readonly}
			oninput={(event) => (typed = event.currentTarget.value)}
			onblur={commit}
			onkeydown={(event) => event.key === 'Enter' && commit()}
		/>
		{#if name}<input type="hidden" {name} {value} />{/if}

		<span class="field-end">
			{#if canClear}
				<button
					type="button"
					class="glyph"
					aria-label="{labels.clear}: {label}"
					onclick={() => set('')}
				>
					<i class="ri-close-circle-fill" aria-hidden="true"></i>
				</button>
			{/if}
			<button
				bind:this={button}
				type="button"
				class="glyph"
				aria-label="{label}: {isDay(value) ? formatDay(value) : 'dd/mm/yyyy'}"
				aria-haspopup="dialog"
				aria-expanded={open}
				disabled={disabled || readonly}
				onclick={toggle}
			>
				<i class="ri-calendar-line" aria-hidden="true"></i>
			</button>
		</span>

		{#if open}
			<div
				bind:this={popup}
				class="popup"
				data-ground="card"
				role="dialog"
				aria-label={label}
				tabindex="-1"
				onkeydown={(event) => {
					if (event.key !== 'Escape') return;
					event.preventDefault();
					event.stopPropagation();
					close();
				}}
				{@attach anchored(() => root, { align: 'end' })}
			>
				<Calendar
					{value}
					{min}
					{max}
					onchange={(day) => {
						set(day);
						close();
					}}
				/>
			</div>
		{/if}
	</div>
</FieldBox>

<style>
	.date {
		position: relative;
		display: flex;
		min-width: 0;
		height: 100%;
	}

	.glyph {
		display: grid;
		place-items: center;
		width: 28px;
		height: 28px;
		padding: 0;
		border: 0;
		border-radius: var(--radius-sm);
		background: none;
		color: var(--vk-icon-secondary);
		cursor: pointer;
	}

	.glyph:hover:enabled {
		color: var(--color-text-hint);
	}

	.glyph:disabled {
		cursor: not-allowed;
	}

	.popup {
		position: fixed;
		inset: auto;
		z-index: 30;
		margin: 0;
		padding: 0;
		border: 0;
		border-radius: var(--radius-popover);
		background: var(--popover-surface);
		color: var(--color-text);
		box-shadow: var(--shadow-md);
	}
</style>
