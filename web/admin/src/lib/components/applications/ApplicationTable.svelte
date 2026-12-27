<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { Application } from '#lib/api/index.js';
	import { Time } from '#lib/components/common/index.js';
	import { Badge, CellCode, CellEmpty, CellText, type Column, DataTable } from '#lib/ui/index.js';
	import { BUILT_IN, profiles } from './applications';

	type Props = {
		empty?: string;
		emptyHint?: string;
		emptyAction?: Snippet;
		applications: Application[];
		onOpen: (application: Application) => void;
		selected?: string[];
		onSelect?: (ids: string[]) => void;
	};

	let {
		applications,
		onOpen,
		selected,
		onSelect,
		empty = 'No applications match this.',
		emptyHint,
		emptyAction
	}: Props = $props();

	const columns: Column<Application>[] = [
		{ key: 'name', label: 'Application', min: '16rem', grow: true, cell: nameCell },
		{ key: 'type', label: 'Type', min: '10rem', cell: typeCell },
		{ key: 'client_id', label: 'Client ID', min: '15rem', cell: clientIdCell },
		{ key: 'last_used_at', label: 'Last used', min: '8rem', cell: lastUsedAtCell },
		{ key: 'status', label: 'Status', min: '7rem', cell: statusCell }
	];
</script>

{#snippet nameCell(application: Application)}
	<CellText title={application.name} detail={application.description || undefined}>
		{#if BUILT_IN.has(application.client_id)}
			<Badge size="sm">Built-in</Badge>
		{/if}
	</CellText>
{/snippet}

{#snippet typeCell(application: Application)}
	{profiles[application.profile].label}
{/snippet}

{#snippet clientIdCell(application: Application)}
	<CellCode value={application.client_id} label={`${application.name}'s client ID`} />
{/snippet}

{#snippet lastUsedAtCell(application: Application)}
	{#if application.last_used_at}
		<Time value={application.last_used_at} relative />
	{:else}
		<CellEmpty label="Never" />
	{/if}
{/snippet}

{#snippet statusCell(application: Application)}
	<Badge size="sm" tone={application.is_enabled ? 'success' : 'neutral'} dot>
		{application.is_enabled ? 'Enabled' : 'Disabled'}
	</Badge>
{/snippet}

<DataTable
	{columns}
	rows={applications}
	{empty}
	{emptyHint}
	{emptyAction}
	onopen={onOpen}
	label={(application) => `Open ${application.name}`}
	canSelect={(application) => !BUILT_IN.has(application.client_id)}
	{selected}
	onselect={onSelect}
/>
