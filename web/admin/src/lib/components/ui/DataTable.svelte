<script lang="ts" generics="Row extends { id: string }">
	import type { Snippet } from 'svelte';
	import Checkbox from './Checkbox.svelte';
	import IconButton from './IconButton.svelte';
	import type { Column } from './table';

	type Props = {
		columns: Column<Row>[];
		rows: Row[];
		/** What the table says with no rows: that nothing exists yet, or that
		    nothing matches what is searched for. */
		empty: string;
		emptyHint?: string;
		emptyAction?: Snippet;
		onOpen?: (row: Row) => void;
		label?: (row: Row) => string;
		selected?: string[];
		onSelect?: (ids: string[]) => void;
		canSelect?: (row: Row) => boolean;
	};

	let {
		columns,
		rows,
		empty,
		emptyHint,
		emptyAction,
		onOpen,
		label,
		selected,
		onSelect,
		canSelect = () => true
	}: Props = $props();

	const selectable = $derived(selected !== undefined && onSelect !== undefined);
	const ticked = $derived(new Set(selected ?? []));
	const choosable = $derived(rows.filter((item) => canSelect(item)));
	const allTicked = $derived(
		choosable.length > 0 && choosable.every((item) => ticked.has(item.id))
	);

	const headerState = $derived<boolean | 'indeterminate'>(
		allTicked ? true : choosable.some((item) => ticked.has(item.id)) ? 'indeterminate' : false
	);

	function tickAll(checked: boolean) {
		onSelect?.(checked ? choosable.map((item) => item.id) : []);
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
		onSelect?.([...elsewhere, ...shown.filter(now)]);
	}

	// A row opens on a click anywhere in it but its own controls: a copy
	// button, a link or a box inside a cell does its own thing, and a drag
	// that selects text opens nothing.
	const ownControl =
		'a, button, input, select, textarea, label, [role="button"], [role="checkbox"], [role="switch"], [role="menuitem"]';

	function openFrom(event: MouseEvent, item: Row) {
		if (!onOpen || event.button !== 0) return;
		const target = event.target instanceof Element ? event.target : null;
		if (target?.closest(ownControl) && !target.closest('.pin')) return;
		if (window.getSelection()?.toString()) return;
		onOpen(item);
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
	class:selectable
	class:openable={onOpen !== undefined}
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
									<Checkbox checked={headerState} onChange={tickAll} title="Select every row" />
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
						{#if onOpen}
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
						class:clickable={onOpen !== undefined}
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
									onChange={(checked) => tick(item.id, checked)}
									disabled={!canSelect(item)}
									title={canSelect(item) ? 'Select this row' : 'This row cannot be selected'}
								/>
							</td>
						{/if}

						{#each columns as column (column.key)}
							<td
								role="cell"
								class:end={column.align === 'end'}
								data-label={labelOf(column)}
								data-hide-below={column.hideBelow}
							>
								{@render column.cell(item)}
							</td>
						{/each}

						{#if onOpen}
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
			<span class="empty-icon"><i class="ri-inbox-2-line" aria-hidden="true"></i></span>
			<strong>{empty}</strong>
			{#if emptyHint}<span class="empty-hint">{emptyHint}</span>{/if}
			{#if emptyAction}<span class="empty-action">{@render emptyAction()}</span>{/if}
		</div>
	{/if}
</div>

<style>
	.table-card {
		position: relative;
		overflow: hidden;
		border: 1px solid var(--color-border);
		border-radius: var(--radius-lg);
		background: var(--color-surface);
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
		font-size: var(--font-size-md);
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

	/* shadcn's table: a quiet header in the text's colour, rows that tint
	   on hover and when chosen. */
	th {
		font: var(--font-body-sm);
		position: relative;
		height: 40px;
		border-bottom: 1px solid var(--color-border);
		background: color-mix(in oklch, var(--muted) 50%, var(--color-surface));
		color: var(--muted-foreground);
		font-weight: var(--font-weight-medium);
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
		height: 44px;
		padding-top: var(--space-1);
		padding-bottom: var(--space-1);
		border-bottom: 1px solid var(--color-border);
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
		--row-tint: color-mix(in oklch, var(--muted) 60%, transparent);
	}

	tr.selected {
		--row-tint: color-mix(in oklch, var(--primary) 7%, transparent);
	}

	tr.selected:hover {
		--row-tint: color-mix(in oklch, var(--primary) 11%, transparent);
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
	}

	.pin {
		right: 0;
		padding-left: var(--space-1);
	}

	.more-before .tick {
		box-shadow:
			var(--nudge-8) 0 var(--nudge-8) calc(-1 * var(--nudge-8)) var(--shadow-edge),
			var(--nudge-1) 0 0 var(--color-border);
	}

	.more-after .pin {
		box-shadow:
			calc(-1 * var(--nudge-8)) 0 var(--nudge-8) calc(-1 * var(--nudge-8)) var(--shadow-edge),
			calc(-1 * var(--nudge-1)) 0 0 var(--color-border);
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
		box-shadow: inset var(--nudge-2) 0 0 var(--primary);
	}

	.pin :global(.control) {
		margin-left: auto;
		color: var(--muted-foreground);
		transition:
			color var(--speed-fast),
			transform var(--speed);
	}

	tr.clickable:hover .pin :global(.control) {
		color: var(--foreground);
		transform: translateX(var(--nudge-2));
	}

	.empty {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: var(--space-2);
		padding: var(--space-6) var(--space-4);
		border-top: 1px solid var(--color-border);
		color: var(--color-text-hint);
		font-size: var(--font-size-md);
		text-align: center;
	}

	.empty strong {
		color: var(--color-text);
		font-size: var(--font-size-md);
		font-weight: var(--font-weight-semibold);
	}

	.empty-hint {
		max-width: 32rem;
	}

	.empty-action {
		margin-top: var(--space-1);
	}

	.empty-icon {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		width: 40px;
		height: 40px;
		border-radius: var(--radius-md);
		background: var(--secondary);
		color: var(--muted-foreground);
		font-size: var(--icon-lg);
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
			border-bottom: 1px solid var(--color-border);
			background: color-mix(in oklch, var(--muted) 50%, var(--color-surface));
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
			color: var(--muted-foreground);
			font: var(--font-body-sm);
			font-weight: var(--font-weight-medium);
		}

		.table-card:not(.selectable) thead {
			display: none;
		}

		tbody tr {
			position: relative;
			display: block;
			padding: var(--space-3) var(--space-4);
			border-bottom: 1px solid var(--color-border);
			background: linear-gradient(var(--row-tint), var(--row-tint)), var(--color-surface);
		}

		tbody tr:last-child {
			border-bottom: none;
		}

		.selectable tbody tr {
			padding-left: calc(var(--space-4) + var(--icon-md) + var(--space-3));
		}

		.openable tbody tr {
			padding-right: calc(var(--space-4) + var(--control-height-sm));
		}

		tr.selected {
			box-shadow: inset var(--nudge-2) 0 0 var(--primary);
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
			font-size: var(--font-size-sm);
			font-weight: var(--font-weight-semibold);
			text-align: left;
			content: attr(data-label);
		}

		td[data-label='']::before {
			display: none;
		}

		td[data-label=''] {
			justify-content: flex-start;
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

		td.pin {
			top: 50%;
			right: var(--space-2);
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
