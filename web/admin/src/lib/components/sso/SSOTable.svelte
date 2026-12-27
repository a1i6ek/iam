<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { SSOConnection } from '#lib/api/index.js';
	import { Badge, CellCount, CellTags, CellText, type Column, DataTable } from '#lib/ui/index.js';
	import { certificateExpiring } from './certificate';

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
	<span class="status">
		<Badge size="sm" tone={connection.is_enabled ? 'success' : 'neutral'} dot>
			{connection.is_enabled ? 'On' : 'Off'}
		</Badge>
		{#if connection.enforce_domains}
			<Badge size="sm" tone="info">Enforced</Badge>
		{/if}
		{#if connection.show_on_login}
			<Badge size="sm">On sign-in page</Badge>
		{/if}
		{#if certificateExpiring(connection)}
			<Badge size="sm" tone="warning">Certificate expiring</Badge>
		{/if}
		{#if connection.metadata_error}
			<Badge size="sm" tone="danger">Metadata read failed</Badge>
		{/if}
	</span>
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
