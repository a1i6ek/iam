<script lang="ts">
	import type { DateValue } from '@internationalized/date';
	import { Calendar } from '#lib/components/shadcn/calendar/index.js';
	import { Input } from '#lib/components/shadcn/input/index.js';
	import * as Popover from '#lib/components/shadcn/popover/index.js';
	import type { IconName } from './icon';
	import { formatDay, parseDay, toDate, toIso } from './date';
	import Field from './Field.svelte';

	type Props = {
		label: string;
		value: string;
		min?: string;
		max?: string;
		icon?: IconName;
		hint?: string;
		error?: string;
		required?: boolean;
		disabled?: boolean;
		readOnly?: boolean;
		clearable?: boolean;
		compact?: boolean;
		name?: string;
		id?: string;
		onChange?: (value: string) => void;
	};

	let {
		label,
		value = $bindable(''),
		min,
		max,
		icon,
		hint,
		error,
		required,
		disabled,
		readOnly,
		clearable = false,
		compact = false,
		name,
		id,
		onChange
	}: Props = $props();

	const selected = $derived(toDate(value));
	const minValue = $derived(toDate(min));
	const maxValue = $derived(toDate(max));
	const canClear = $derived(clearable && value !== '' && !disabled && !readOnly);
	const locked = $derived(disabled || readOnly);

	let open = $state(false);
	let typed = $state<string | undefined>();
	const text = $derived(typed ?? (selected ? formatDay(selected) : ''));

	function outside(day: DateValue) {
		return (minValue && day.compare(minValue) < 0) || (maxValue && day.compare(maxValue) > 0);
	}

	function set(next: string) {
		typed = undefined;
		if (next === value) return;
		value = next;
		onChange?.(next);
	}

	// A typed day is taken when it is whole and allowed, else the field goes
	// back to the day it held.
	function commit() {
		if (typed === undefined) return;
		if (typed.trim() === '') return set(clearable || !required ? '' : value);
		const day = parseDay(typed);
		set(day && !outside(day) ? toIso(day) : value);
	}
</script>

<Field {label} {icon} {hint} {error} {required} {disabled} {readOnly} {compact} {open} {id}>
	{#snippet children(control)}
		<div class="relative flex min-w-0">
			<Input
				{...control}
				value={text}
				placeholder="dd/mm/yyyy"
				autocomplete="off"
				inputmode="numeric"
				readonly={readOnly}
				class={canClear ? 'pr-16' : 'pr-9'}
				data-held
				oninput={(event) => (typed = event.currentTarget.value)}
				onblur={commit}
				onkeydown={(event) => {
					if (event.key === 'Enter') commit();
				}}
			/>
			{#if name}<input type="hidden" {name} {value} />{/if}

			{#if canClear}
				<button
					type="button"
					class="text-muted-foreground hover:text-foreground focus-visible:ring-ring/50 absolute top-1/2 right-8 flex size-6 -translate-y-1/2 items-center justify-center rounded-full outline-none focus-visible:ring-3"
					aria-label="Clear {label}"
					onclick={() => set('')}
				>
					<i class="ri-close-line" aria-hidden="true"></i>
				</button>
			{/if}

			<Popover.Root bind:open>
				<Popover.Trigger
					disabled={locked}
					aria-label="Choose {label}"
					class="text-muted-foreground hover:text-foreground focus-visible:ring-ring/50 aria-expanded:text-foreground absolute top-1/2 right-1 flex size-7 -translate-y-1/2 items-center justify-center rounded-full outline-none focus-visible:ring-3 disabled:opacity-50"
				>
					<i class="ri-calendar-line" aria-hidden="true"></i>
				</Popover.Trigger>
				<Popover.Content class="w-auto p-0" align="end">
					<Calendar
						type="single"
						value={selected}
						{minValue}
						{maxValue}
						locale="en-GB"
						weekStartsOn={1}
						fixedWeeks
						captionLayout="dropdown"
						onValueChange={(day) => {
							set(day ? toIso(day) : '');
							open = false;
						}}
					/>
				</Popover.Content>
			</Popover.Root>
		</div>
	{/snippet}
</Field>
