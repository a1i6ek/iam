<script lang="ts">
	import type { Snippet } from 'svelte';
	import { page } from '$app/state';
	import type { LogEntry } from '#lib/api/index.js';
	import { Time } from '#lib/components/common/index.js';
	import { Badge, CellEmpty, type Column, DataTable } from '#lib/ui/index.js';
	import { describeUserAgent, formatDateTime } from '#lib/utils/format.js';
	import { describe } from './actions';
	import { actorTypeLabels } from './filters';

	type Props = {
		emptyHint?: string;
		emptyAction?: Snippet;
		events: LogEntry[];
		empty?: string;
		onOpen?: (entry: LogEntry) => void;
	};

	let {
		events,
		empty = 'Nothing has happened yet.',
		emptyHint,
		emptyAction,
		onOpen
	}: Props = $props();

	const columns: Column<LogEntry>[] = [
		{ key: 'event', label: 'Event', min: '13rem', cell: eventCell },
		{ key: 'what', label: 'What happened', min: '22rem', grow: true, cell: whatCell },
		{ key: 'from', label: 'From', min: '10rem', cell: fromCell },
		{ key: 'when', label: 'When', min: '7rem', align: 'end', cell: whenCell }
	];

	const actorIcons = {
		admin: 'ri-shield-user-line',
		user: 'ri-user-line',
		system: 'ri-server-line'
	} as const;
</script>

{#snippet eventCell(event: LogEntry)}
	{@const said = describe(event)}
	<Badge size="sm" tone={said.tone} dot>{said.label}</Badge>
{/snippet}

{#snippet whatCell(event: LogEntry)}
	{@const said = describe(event)}
	<span class="sentence">
		<span class="actor" title={actorTypeLabels[event.actor_type]}>
			<i class={actorIcons[event.actor_type]} aria-hidden="true"></i>
			<b>{said.actor}</b>
		</span>
		{said.verb}
		{#if said.subject}<span class:name={said.named}>{said.subject}</span>{/if}
		{said.after}
	</span>
	{#if said.detail}<span class="detail {said.tone}">{said.detail}</span>{/if}
{/snippet}

{#snippet fromCell(event: LogEntry)}
	<span class="from">
		{#if event.ip}<code>{event.ip}</code>{:else}<CellEmpty />{/if}
		{#if event.user_agent}
			<small title={event.user_agent}>{describeUserAgent(event.user_agent)}</small>
		{/if}
	</span>
{/snippet}

{#snippet whenCell(event: LogEntry)}
	<Time value={event.created_at} relative />
{/snippet}

<DataTable
	{columns}
	rows={events}
	{empty}
	{emptyHint}
	{emptyAction}
	onopen={onOpen}
	label={(entry) =>
		`Open ${describe(entry).label}, ${formatDateTime(entry.created_at, page.data.timeZone)}`}
/>

<style>
	.sentence {
		color: var(--color-text-hint);
	}

	.actor {
		display: inline-flex;
		align-items: center;
		gap: var(--nudge-4);
	}

	.actor i {
		color: var(--color-text-hint);
	}

	.sentence b,
	.name {
		color: var(--color-text);
		font-weight: var(--font-weight-semibold);
	}

	.detail {
		font: var(--font-caption);
		display: block;
		margin-top: var(--nudge-2);
		color: var(--color-text-hint);
	}

	.detail.danger {
		color: var(--color-danger);
	}

	.from {
		display: flex;
		flex-direction: column;
	}

	code {
		font: var(--font-body-sm);
		font-family: var(--font-family-mono);
	}

	small {
		font: var(--font-caption);
		color: var(--color-text-hint);
	}
</style>
