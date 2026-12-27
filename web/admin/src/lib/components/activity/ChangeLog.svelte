<script lang="ts">
	import type { APILogEntry } from '#lib/api/index.js';
	import { Time } from '#lib/components/common/index.js';
	import {
		Alert,
		Badge,
		CellEmpty,
		type Column,
		type ColorPalette,
		DataTable,
		IconButton,
		Note
	} from '#lib/ui/index.js';

	/** What was changed about one thing, newest first, on that thing's page. */
	type Props = {
		about: string;
		logs: {
			data?: APILogEntry[];
			isPending: boolean;
			isError: boolean;
			isFetching: boolean;
			refetch: () => unknown;
		};
		labelOf: (action: string) => { label: string; tone: ColorPalette };
		detailOf: (entry: APILogEntry) => string;
		empty: string;
	};

	let { about, logs, labelOf, detailOf, empty }: Props = $props();

	const columns: Column<APILogEntry>[] = [
		{ key: 'event', label: 'Event', min: '12rem', cell: eventCell },
		{ key: 'details', label: 'Details', min: '14rem', grow: true, cell: detailsCell },
		{ key: 'by', label: 'By', min: '12rem', cell: byCell },
		{ key: 'ip', label: 'From', min: '8rem', hideBelow: '64rem', cell: fromCell },
		{ key: 'when', label: 'When', min: '10rem', align: 'end', cell: whenCell }
	];
</script>

{#snippet eventCell(entry: APILogEntry)}
	{@const known = labelOf(entry.action)}
	<Badge size="sm" tone={known.tone} dot>{known.label}</Badge>
{/snippet}

{#snippet detailsCell(entry: APILogEntry)}
	{@const detail = detailOf(entry)}
	{#if detail}<span class="detail" title={detail}>{detail}</span>{:else}<CellEmpty />{/if}
{/snippet}

{#snippet byCell(entry: APILogEntry)}
	{entry.actor || 'System'}
{/snippet}

{#snippet fromCell(entry: APILogEntry)}
	{#if entry.ip}<code>{entry.ip}</code>{:else}<CellEmpty />{/if}
{/snippet}

{#snippet whenCell(entry: APILogEntry)}
	<Time value={entry.created_at} />
{/snippet}

<div class="head">
	<Note size="sm">{about}</Note>
	<IconButton
		icon="ri-refresh-line"
		label="Refresh the log"
		loading={logs.isFetching}
		onclick={() => logs.refetch()}
	/>
</div>

{#if logs.isPending}
	<Note>Loading the log…</Note>
{:else if logs.isError}
	<Alert>Could not load the log.</Alert>
{:else}
	<DataTable {columns} rows={logs.data ?? []} {empty} />
{/if}

<style>
	.head {
		display: flex;
		align-items: flex-start;
		justify-content: space-between;
		gap: var(--space-3);
		margin-bottom: var(--space-3);
	}

	.detail {
		display: block;
		max-width: 36rem;
		overflow: hidden;
		text-overflow: ellipsis;
	}

	code {
		font: var(--font-body-sm);
		font-family: var(--font-family-mono);
	}
</style>
