<script lang="ts">
	import type { Snippet } from 'svelte';
	import { page } from '$app/state';
	import type { LogEntry } from '#lib/api/index.js';
	import { DataTable, Tag, type Column, Time } from '#lib/components/ui/index.js';
	import { describeUserAgent, formatDateTime } from '#lib/utils/format.js';
	import { describe } from './actions';
	import { actorTypeLabels } from './filters';

	type Props = {
		emptyHint?: string;
		emptyAction?: Snippet;
		events: LogEntry[];
		empty?: string;
		/** Opens an entry in full. */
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
	<span class="event">
		<span class="icon {said.tone}"><i class={said.icon} aria-hidden="true"></i></span>
		<Tag tone={said.tone} small strong>{said.label}</Tag>
	</span>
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
		<code>{event.ip || '—'}</code>
		{#if event.user_agent}
			<small title={event.user_agent}>{describeUserAgent(event.user_agent)}</small>
		{/if}
	</span>
{/snippet}

{#snippet whenCell(event: LogEntry)}
	<span class="when"><Time value={event.created_at} relative /></span>
{/snippet}

<DataTable
	{columns}
	rows={events}
	{empty}
	{emptyHint}
	{emptyAction}
	{onOpen}
	label={(entry) =>
		`Open ${describe(entry).label}, ${formatDateTime(entry.created_at, page.data.timeZone)}`}
/>

<style>
	.event {
		display: flex;
		align-items: center;
		gap: var(--space-2);
	}

	.icon {
		display: grid;
		flex: none;
		place-items: center;
		width: 26px;
		height: 26px;
		border-radius: var(--radius-control-sm);
		background: var(--color-field);
		color: var(--color-text-hint);
	}

	.icon.success {
		background: var(--surface-success);
		color: var(--color-success);
	}

	.icon.danger {
		background: var(--surface-danger);
		color: var(--color-danger);
	}

	.icon.warning {
		background: var(--surface-warning);
		color: var(--color-warning);
	}

	.sentence {
		color: var(--color-text-hint);
		font-size: var(--font-size-md);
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
		display: block;
		margin-top: var(--nudge-2);
		color: var(--color-text-hint);
		font-size: var(--font-size-sm);
	}

	.detail.danger {
		color: var(--color-danger);
	}

	.from {
		display: flex;
		flex-direction: column;
	}

	code {
		font-family: var(--font-family-mono);
		font-size: var(--font-size-md);
	}

	small {
		color: var(--color-text-hint);
		font-size: var(--font-size-sm);
	}

	.when {
		color: var(--color-text-hint);
		font-size: var(--font-size-md);
	}
</style>
