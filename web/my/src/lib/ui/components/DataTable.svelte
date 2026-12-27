<script lang="ts" generics="Row extends { id: string }">
	import type { Snippet } from 'svelte';
	import type { Column } from '../lib/table';
	import Checkbox from './Checkbox.svelte';
	import EmptyState from './EmptyState.svelte';
	import IconButton from './IconButton.svelte';

	type Props = {
		columns: Column<Row>[];
		rows: Row[];
		/** What the table says with no rows: that nothing exists yet, or that
		    nothing matches what is searched for. */
		empty: string;
		emptyHint?: string;
		emptyAction?: Snippet;
		onopen?: (row: Row) => void;
		label?: (row: Row) => string;
		selected?: string[];
		onselect?: (ids: string[]) => void;
		canSelect?: (row: Row) => boolean;
	};

	let {
		columns,
		rows,
		empty,
		emptyHint,
		emptyAction,
		onopen,
		label,
		selected,
		onselect,
		canSelect = () => true
	}: Props = $props();

	const selectable = $derived(selected !== undefined && onselect !== undefined);
	const ticked = $derived(new Set(selected ?? []));
	const choosable = $derived(rows.filter((item) => canSelect(item)));
	const allTicked = $derived(
		choosable.length > 0 && choosable.every((item) => ticked.has(item.id))
	);

	const headerState = $derived<boolean | 'indeterminate'>(
		allTicked ? true : choosable.some((item) => ticked.has(item.id)) ? 'indeterminate' : false
	);

	function tickAll(checked: boolean) {
		onselect?.(checked ? choosable.map((item) => item.id) : []);
	}

	// Shift-click ticks or clears every row from the last one clicked.
	let anchor = $state<string | undefined>();
	let extending = false;

	function tick(id: string, checked: boolean) {
		const from = anchor === undefined ? -1 : rows.findIndex((item) => item.id === anchor);
		const to = rows.findIndex((item) => item.id === id);
		const span =
			extending && from !== -1 && to !== -1
				? rows.slice(Math.min(from, to), Math.max(from, to) + 1).filter((item) => canSelect(item))
				: rows.filter((item) => item.id === id);
		const changed = span.map((item) => item.id);
		const now = (rowId: string) =>
			changed.includes(rowId) ? checked : (selected ?? []).includes(rowId);
		anchor = id;
		// A row ticked elsewhere, on another page of results, stays ticked.
		const shown = rows.map((item) => item.id);
		const elsewhere = (selected ?? []).filter((rowId) => !shown.includes(rowId));
		onselect?.([...elsewhere, ...shown.filter(now)]);
	}

	// A row opens on a click anywhere in it but its own controls: a copy
	// button, a link or a box inside a cell does its own thing, and a drag
	// that selects text opens nothing.
	const ownControl =
		'a, button, input, select, textarea, label, [role="button"], [role="checkbox"], [role="switch"], [role="menuitem"]';

	function openFrom(event: MouseEvent, item: Row) {
		if (!onopen || event.button !== 0) return;
		const target = event.target instanceof Element ? event.target : null;
		if (target?.closest(ownControl) && !target.closest('.pin')) return;
		if (window.getSelection()?.toString()) return;
		onopen(item);
	}

	const heading = $derived(columns.some((column) => column.label));

	let scroller = $state<HTMLElement>();
	let table = $state<HTMLTableElement>();

	let moreBefore = $state(false);
	let moreAfter = $state(false);

	function measure() {
		if (!scroller) return;
		const { scrollLeft, scrollWidth, clientWidth } = scroller;
		moreBefore = scrollLeft > 1;
		moreAfter = scrollLeft + clientWidth < scrollWidth - 1;
	}

	$effect(() => {
		if (!scroller || !table) return;
		const observer = new ResizeObserver(measure);
		observer.observe(scroller);
		observer.observe(table);
		return () => observer.disconnect();
	});

	function labelOf(column: Column<Row>): string {
		return column.hideLabel ? '' : (column.label ?? '');
	}
</script>

<div
	class="table-card"
	data-ground="card"
	class:selectable
	class:openable={onopen !== undefined}
	class:more-before={moreBefore}
	class:more-after={moreAfter}
>
	<div class="scroller" bind:this={scroller} onscroll={measure}>
		<!-- svelte-ignore a11y_no_redundant_roles -->
		<table bind:this={table} role="table">
			{#if heading}
				<!-- svelte-ignore a11y_no_redundant_roles -->
				<thead role="rowgroup">
					<!-- svelte-ignore a11y_no_redundant_roles -->
					<tr role="row">
						{#if selectable}
							<th class="tick" role="columnheader">
								<span class="tick-all">
									<Checkbox checked={headerState} onchange={tickAll} title="Select every row" />
									<span class="tick-label" aria-hidden="true">Select every row</span>
								</span>
							</th>
						{/if}

						{#each columns as column (column.key)}
							<th
								scope="col"
								role="columnheader"
								style:min-width={column.min}
								class:end={column.align === 'end'}
								class:grow={column.grow}
								data-hide-below={column.hideBelow}
							>
								{#if column.hideLabel}
									<span class="sr-only">{column.label}</span>
								{:else}
									{column.label}
								{/if}
							</th>
						{/each}
						{#if onopen}
							<th class="pin" role="columnheader"><span class="sr-only">Open</span></th>
						{/if}
					</tr>
				</thead>
			{/if}

			<!-- svelte-ignore a11y_no_redundant_roles -->
			<tbody role="rowgroup">
				{#each rows as item (item.id)}
					<!-- svelte-ignore a11y_no_redundant_roles -->
					<tr
						role="row"
						class:clickable={onopen !== undefined}
						class:selected={ticked.has(item.id)}
						aria-selected={selectable ? ticked.has(item.id) : undefined}
						onclick={(event) => openFrom(event, item)}
					>
						{#if selectable}
							<td
								class="tick"
								role="cell"
								onclickcapture={(event) => (extending = event.shiftKey)}
								onclick={(event) => event.stopPropagation()}
							>
								<Checkbox
									checked={ticked.has(item.id)}
									onchange={(checked) => tick(item.id, checked)}
									disabled={!canSelect(item)}
									title={canSelect(item) ? 'Select this row' : 'This row cannot be selected'}
								/>
							</td>
						{/if}

						{#each columns as column, index (column.key)}
							<td
								role="cell"
								class:lead={index === 0}
								class:end={column.align === 'end'}
								data-label={labelOf(column)}
								data-hide-below={column.hideBelow}
							>
								{@render column.cell(item)}
							</td>
						{/each}

						{#if onopen}
							<td class="pin" role="cell">
								<IconButton
									icon="ri-arrow-right-s-line"
									label={label?.(item) ?? 'Open'}
									size="sm"
									placement="left"
								/>
							</td>
						{/if}
					</tr>
				{/each}
			</tbody>
		</table>
	</div>

	{#if rows.length === 0}
		<div class="empty" role="status">
			<EmptyState icon="ri-inbox-2-line" title={empty} actions={emptyAction}>
				{#if emptyHint}{emptyHint}{/if}
			</EmptyState>
		</div>
	{/if}
</div>

<style>
	.table-card {
		position: relative;
		overflow: hidden;
		border-radius: var(--radius-surface);
		background: var(--color-surface);
		box-shadow: var(--shadow-card);
		container: data-table / inline-size;
	}

	.table-card::before,
	.table-card::after {
		position: absolute;
		top: 0;
		bottom: 0;
		z-index: 2;
		width: var(--space-5);
		opacity: 0;
		pointer-events: none;
		transition: opacity var(--speed);
		content: '';
	}

	.table-card::before {
		left: 0;
		background: linear-gradient(to right, var(--color-surface), transparent);
	}

	.table-card::after {
		right: 0;
		background: linear-gradient(to left, var(--color-surface), transparent);
	}

	.table-card.more-before:not(.selectable)::before,
	.table-card.more-after:not(.openable)::after {
		opacity: 1;
	}

	.scroller {
		overflow-x: auto;
		overscroll-behavior-x: contain;
	}

	table {
		width: 100%;
		border-collapse: separate;
		border-spacing: 0;
		font: var(--font-body);
	}

	th,
	td {
		padding: 0 var(--space-3);
		text-align: left;
		vertical-align: middle;
		white-space: nowrap;
	}

	th:first-child,
	td:first-child {
		padding-left: var(--space-4);
	}

	th:last-child,
	td:last-child {
		padding-right: var(--space-4);
	}

	th {
		font: var(--font-body-sm);
		position: relative;
		height: 40px;
		border-bottom: var(--vk-border-width) solid var(--color-border);
		background: var(--color-surface);
		color: var(--color-text-hint);
	}

	th.grow {
		width: 100%;
	}

	th.end,
	td.end {
		text-align: right;
		font-variant-numeric: tabular-nums;
	}

	tbody tr {
		--row-tint: transparent;
	}

	td {
		height: 52px;
		padding-top: var(--space-1);
		padding-bottom: var(--space-1);
		border-bottom: var(--vk-border-width) solid var(--color-border);
		background: linear-gradient(var(--row-tint), var(--row-tint)), var(--color-surface);
		color: var(--color-text);
		transition: background-color var(--speed-fast);
	}

	tbody tr:last-child td {
		border-bottom: none;
	}

	tr.clickable {
		cursor: pointer;
	}

	tr.clickable:hover,
	tr.clickable:has(:focus-visible) {
		--row-tint: var(--vk-hover);
	}

	tr.selected {
		--row-tint: var(--vk-info-soft);
	}

	tr.selected:hover {
		--row-tint: var(--vk-info-soft-hover);
	}

	.tick,
	.pin {
		position: sticky;
		z-index: 1;
		width: 1%;
		transition: box-shadow var(--speed);
	}

	.tick {
		left: 0;
		padding-right: var(--space-2);
		line-height: 0;
		user-select: none;
	}

	.pin {
		right: 0;
		padding-left: var(--space-1);
	}

	.more-before .tick {
		box-shadow:
			var(--nudge-8) 0 var(--nudge-8) calc(-1 * var(--nudge-8)) var(--vk-pressed),
			var(--vk-border-width) 0 0 var(--color-border);
	}

	.more-after .pin {
		box-shadow:
			calc(-1 * var(--nudge-8)) 0 var(--nudge-8) calc(-1 * var(--nudge-8)) var(--vk-pressed),
			calc(-1 * var(--vk-border-width)) 0 0 var(--color-border);
	}

	.tick-all {
		display: inline-flex;
		align-items: center;
		gap: var(--space-2);
	}

	.tick-label {
		display: none;
	}

	tr.selected > .tick {
		box-shadow: inset var(--nudge-2) 0 0 var(--vk-brand);
	}

	.pin :global(.control) {
		margin-left: auto;
		color: var(--color-text-hint);
		transition:
			color var(--speed-fast),
			transform var(--speed);
	}

	tr.clickable:hover .pin :global(.control) {
		color: var(--color-text);
		transform: translateX(var(--nudge-2));
	}

	@container data-table (max-width: 80rem) {
		th[data-hide-below='80rem'],
		td[data-hide-below='80rem'] {
			display: none;
		}
	}

	@container data-table (max-width: 64rem) {
		th[data-hide-below='64rem'],
		td[data-hide-below='64rem'] {
			display: none;
		}
	}

	@container data-table (max-width: 40rem) {
		table,
		tbody {
			display: block;
		}

		thead {
			display: block;
		}

		thead tr {
			display: flex;
			align-items: center;
			min-height: 40px;
			border-bottom: var(--vk-border-width) solid var(--color-border);
			background: var(--color-surface);
		}

		thead th {
			display: none;
		}

		thead th.tick {
			display: block;
			position: static;
			height: auto;
			padding: 0 var(--space-4);
			border: none;
			box-shadow: none;
			line-height: var(--line-height-md);
		}

		.tick-label {
			display: inline;
			color: var(--color-text-hint);
			font: var(--font-body-sm);
		}

		.table-card:not(.selectable) thead {
			display: none;
		}

		tbody tr {
			position: relative;
			display: block;
			padding: var(--space-3) var(--space-4);
			border-bottom: var(--vk-border-width) solid var(--color-border);
			background: linear-gradient(var(--row-tint), var(--row-tint)), var(--color-surface);
		}

		tbody tr:last-child {
			border-bottom: none;
		}

		.selectable tbody tr {
			padding-left: calc(var(--space-4) + var(--field-icon-sm) + var(--space-3));
		}

		.openable tbody tr {
			padding-right: calc(var(--space-4) + var(--control-height-sm));
		}

		tr.selected {
			box-shadow: inset var(--nudge-2) 0 0 var(--vk-brand);
		}

		td,
		td:first-child,
		td:last-child {
			display: flex;
			align-items: center;
			justify-content: space-between;
			gap: var(--space-3);
			height: auto;
			min-height: 28px;
			padding: var(--nudge-2) 0;
			border: none;
			background: none;
			box-shadow: none;
			text-align: right;
			white-space: normal;
			overflow-wrap: anywhere;
		}

		td::before {
			flex: none;
			max-width: 45%;
			color: var(--color-text-hint);
			font: var(--font-body-sm);
			text-align: left;
			content: attr(data-label);
		}

		td[data-label='']::before {
			display: none;
		}

		td[data-label=''] {
			justify-content: flex-start;
		}

		/* What the row is, across the card's top. */
		td.lead {
			justify-content: flex-start;
			text-align: left;
		}

		td.lead::before {
			display: none;
		}

		td > :global(*) {
			min-width: 0;
		}

		td.lead > :global(:only-child),
		td.lead :global(.cell-text) {
			flex: 1;
		}

		td.tick,
		td.pin {
			position: absolute;
			width: auto;
			min-height: 0;
			padding: 0;
			box-shadow: none;
		}

		td.tick {
			top: calc(var(--space-3) + var(--nudge-6));
			left: var(--space-4);
		}

		.table-card td.pin {
			top: 50%;
			right: var(--space-2);
			box-shadow: none;
			transform: translateY(-50%);
		}

		td.tick::before,
		td.pin::before {
			display: none;
		}

		.table-card::before,
		.table-card::after {
			display: none;
		}
	}

	@media (prefers-reduced-motion: reduce) {
		td,
		.pin :global(.control) {
			transition: none;
		}
	}
</style>
