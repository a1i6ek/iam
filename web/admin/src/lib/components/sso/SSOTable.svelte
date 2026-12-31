<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { SSOConnection } from '#lib/api/index.js';
	import { Badge, CellCount, CellTags, CellText, type Column, DataTable } from '#lib/ui/index.js';
	import { problemsOf, stateOf } from './state';

	type Props = {
		emptyHint?: string;
		emptyAction?: Snippet;
		connections: SSOConnection[];
		onOpen: (connection: SSOConnection) => void;
		empty: string;
	};

	let { connections, onOpen, empty, emptyHint, emptyAction }: Props = $props();

	const columns = $derived<Column<SSOConnection>[]>([
		{ key: 'connection', label: 'Connection', min: '14rem', grow: true, cell: connectionCell },
		{ key: 'domains', label: 'Domains', min: '14rem', cell: domainsCell },
		{ key: 'status', label: 'Status', min: '14rem', cell: statusCell },
		{ key: 'access', label: 'Single sign-on', min: '8rem', cell: accessCell },
		{ key: 'users', label: 'Users', min: '6rem', align: 'end', cell: usersCell }
	]);
</script>

{#snippet connectionCell(connection: SSOConnection)}
	<CellText
		title={connection.name}
		detail={connection.protocol === 'saml' ? 'SAML 2.0' : 'OpenID Connect'}
	/>
{/snippet}

{#snippet domainsCell(connection: SSOConnection)}
	<CellTags tags={connection.domains} mono />
{/snippet}

{#snippet usersCell(connection: SSOConnection)}
	<CellCount count={connection.users} />
{/snippet}

{#snippet statusCell(connection: SSOConnection)}
	{@const state = stateOf(connection)}
	<span class="status">
		<Badge size="sm" tone={state.tone} dot>{state.label}</Badge>
		{#each problemsOf(connection) as problem (problem.short)}
			<Badge size="sm" tone="warning">{problem.short}</Badge>
		{/each}
	</span>
{/snippet}

{#snippet accessCell(connection: SSOConnection)}
	{connection.enforce_domains ? 'Required' : 'Optional'}
{/snippet}

<DataTable
	{columns}
	rows={connections}
	{empty}
	{emptyHint}
	{emptyAction}
	onopen={onOpen}
	label={(connection) => connection.name}
/>

<style>
	.status {
		display: inline-flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2);
	}
</style>
