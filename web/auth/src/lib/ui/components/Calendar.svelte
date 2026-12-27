<script lang="ts">
	import { tick } from 'svelte';
	import { addDays, addMonths, formatDay, isDay, todayIso, weeksOf, within } from '../lib/date';
	import { useLabels } from '../lib/labels';
	import IconButton from './IconButton.svelte';
	import Select from './Select.svelte';

	type Props = {
		/** A day, "2026-12-27", or none. */
		value: string;
		min?: string;
		max?: string;
		/** Names the months and weekdays. */
		locale?: string;
		onchange: (day: string) => void;
	};

	let { value, min, max, locale = 'en-GB', onchange }: Props = $props();

	const labels = useLabels();
	const today = todayIso();

	const clamp = (day: string) => (min && day < min ? min : max && day > max ? max : day);

	// The day the arrows are on; the month shown is its own.
	// svelte-ignore state_referenced_locally
	let cursor = $state(clamp(isDay(value) ? value : today));
	let grid = $state<HTMLTableElement>();

	const weeks = $derived(weeksOf(cursor));
	const month = $derived(cursor.slice(0, 7));
	const year = $derived(Number(cursor.slice(0, 4)));

	const nameIn = (day: string, options: Intl.DateTimeFormatOptions) =>
		new Intl.DateTimeFormat(locale, { ...options, timeZone: 'UTC' }).format(
			new Date(`${day}T00:00:00Z`)
		);

	const months = $derived(
		Array.from({ length: 12 }, (_, index) => {
			const number = String(index + 1).padStart(2, '0');
			const first = `${cursor.slice(0, 4)}-${number}-01`;
			return {
				value: number,
				label: nameIn(first, { month: 'long' }),
				disabled: !within(addDays(addMonths(first, 1), -1), min) || !within(first, undefined, max)
			};
		})
	);
	const years = $derived.by(() => {
		const from = min ? Number(min.slice(0, 4)) : year - 10;
		const to = max ? Number(max.slice(0, 4)) : year + 10;
		return Array.from({ length: Math.max(to - from, 0) + 1 }, (_, index) => String(to - index));
	});

	const before = $derived(within(addDays(`${month}-01`, -1), min));
	const after = $derived(within(addMonths(`${month}-01`, 1), undefined, max));

	async function go(day: string) {
		cursor = clamp(day);
		await tick();
		grid?.querySelector<HTMLElement>('button[tabindex="0"]')?.focus();
	}

	function keydown(event: KeyboardEvent) {
		const weekday = (new Date(`${cursor}T00:00:00Z`).getUTCDay() + 6) % 7;
		const to = {
			ArrowLeft: () => addDays(cursor, -1),
			ArrowRight: () => addDays(cursor, 1),
			ArrowUp: () => addDays(cursor, -7),
			ArrowDown: () => addDays(cursor, 7),
			Home: () => addDays(cursor, -weekday),
			End: () => addDays(cursor, 6 - weekday),
			PageUp: () => addMonths(cursor, event.shiftKey ? -12 : -1),
			PageDown: () => addMonths(cursor, event.shiftKey ? 12 : 1)
		}[event.key];
		if (!to) return;

		event.preventDefault();
		void go(to());
	}
</script>

<div class="calendar">
	<div class="head">
		<IconButton
			icon="ri-arrow-left-s-line"
			label={labels.previousMonth}
			size="sm"
			disabled={!before}
			onclick={() => (cursor = clamp(addMonths(cursor, -1)))}
		/>
		<div class="pickers">
			<Select
				label={labels.month}
				look="none"
				size="sm"
				options={months}
				value={month.slice(5)}
				onchange={(next) =>
					(cursor = clamp(addMonths(cursor, Number(next) - Number(month.slice(5)))))}
			/>
			<Select
				label={labels.year}
				look="none"
				size="sm"
				options={years}
				value={String(year)}
				onchange={(next) => (cursor = clamp(addMonths(cursor, (Number(next) - year) * 12)))}
			/>
		</div>
		<IconButton
			icon="ri-arrow-right-s-line"
			label={labels.nextMonth}
			size="sm"
			disabled={!after}
			onclick={() => (cursor = clamp(addMonths(cursor, 1)))}
		/>
	</div>

	<table
		bind:this={grid}
		role="grid"
		aria-label={nameIn(cursor, { month: 'long', year: 'numeric' })}
		onkeydown={keydown}
	>
		<thead>
			<tr>
				{#each weeks[0] as day (day)}
					<th scope="col" abbr={nameIn(day, { weekday: 'long' })}>
						{nameIn(day, { weekday: 'short' })}
					</th>
				{/each}
			</tr>
		</thead>
		<tbody>
			{#each weeks as week (week[0])}
				<tr>
					{#each week as day (day)}
						<td role="gridcell" aria-selected={day === value}>
							<button
								type="button"
								tabindex={day === cursor ? 0 : -1}
								class:other={!day.startsWith(month)}
								class:today={day === today}
								class:chosen={day === value}
								aria-label={nameIn(day, { dateStyle: 'full' })}
								aria-current={day === today ? 'date' : undefined}
								disabled={!within(day, min, max)}
								title={day === today ? formatDay(day) : undefined}
								onclick={() => onchange(day)}>{Number(day.slice(8))}</button
							>
						</td>
					{/each}
				</tr>
			{/each}
		</tbody>
	</table>
</div>

<style>
	.calendar {
		width: 19rem;
		padding: var(--space-3);
	}

	.head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-1);
		margin-bottom: var(--space-2);
	}

	.pickers {
		display: grid;
		flex: 1;
		grid-template-columns: 1.4fr 1fr;
		gap: var(--space-1);
	}

	table {
		width: 100%;
		border-collapse: collapse;
		table-layout: fixed;
	}

	th {
		height: 28px;
		padding: 0;
		color: var(--color-text-hint);
		font: var(--font-caption);
	}

	td {
		padding: 0 var(--vk-border-width) var(--nudge-2);
	}

	td button {
		display: block;
		width: 100%;
		height: 36px;
		padding: 0;
		border: var(--vk-border-width) solid transparent;
		border-radius: var(--radius-md);
		background: none;
		color: var(--color-text);
		font: var(--font-body-lg);
		font-variant-numeric: tabular-nums;
		text-align: center;
		cursor: pointer;
	}

	td button:hover:enabled {
		background: var(--vk-hover);
	}

	.other {
		color: var(--color-text-hint);
	}

	.today {
		border-color: var(--vk-line-strong);
	}

	td .chosen,
	td .chosen:hover:enabled {
		border-color: transparent;
		background: var(--vk-accent);
		color: var(--vk-on-accent);
	}

	td button:disabled {
		opacity: 0.4;
		cursor: not-allowed;
	}
</style>
