<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { API } from '#lib/api/index.js';
	import {
		Badge,
		CellCode,
		CellCount,
		CellTags,
		CellText,
		type Column,
		DataTable
	} from '#lib/ui/index.js';

	type Props = {
		empty?: string;
		emptyHint?: string;
		emptyAction?: Snippet;
		apis: API[];
		onOpen: (api: API) => void;
		selected?: string[];
		onSelect?: (ids: string[]) => void;
	};

	let {
		apis,
		onOpen,
		selected,
		onSelect,
		empty = 'No APIs yet. Register one to give applications something to ask for tokens for.',
		emptyHint,
		emptyAction
	}: Props = $props();

	const columns: Column<API>[] = [
		{ key: 'name', label: 'API', min: '14rem', grow: true, cell: nameCell },
		{ key: 'identifier', label: 'Identifier', min: '14rem', cell: identifierCell },
		{ key: 'scopes', label: 'Scopes', min: '12rem', cell: scopesCell },
		{ key: 'access', label: 'Access', min: '8rem', cell: accessCell },
		{
			key: 'applications',
			label: 'Applications',
			min: '6rem',
			align: 'end',
			cell: applicationsCell
		}
	];
</script>

{#snippet nameCell(api: API)}
	<CellText title={api.name} detail={api.description || undefined}>
		{#if api.system}
			<Badge size="sm">Built-in</Badge>
		{/if}
	</CellText>
{/snippet}

{#snippet identifierCell(api: API)}
	<CellCode value={api.identifier} label={`${api.name}'s identifier`} />
{/snippet}

{#snippet scopesCell(api: API)}
	<CellTags tags={api.scopes.map((scope) => scope.name)} mono />
{/snippet}

{#snippet accessCell(api: API)}
	<Badge size="sm" tone={api.enforce_roles ? 'success' : 'neutral'} dot>
		{api.enforce_roles ? 'By roles' : 'By application'}
	</Badge>
{/snippet}

{#snippet applicationsCell(api: API)}
	<CellCount count={api.application_count} />
{/snippet}

<DataTable
	{columns}
	rows={apis}
	{empty}
	{emptyHint}
	{emptyAction}
	onopen={onOpen}
	label={(api) => `Open ${api.name}`}
	{selected}
	onselect={onSelect}
/>
