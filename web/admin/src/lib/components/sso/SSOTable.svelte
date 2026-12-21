<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { SSOConnection } from '#lib/api/index.js';
	import { Badge, Code, type Column, DataTable, Tag } from '#lib/components/ui/index.js';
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
		{ key: 'users', label: 'Users', min: '7rem', cell: usersCell },
		{ key: 'status', label: 'Status', min: '14rem', cell: statusCell }
	]);
</script>

{#snippet connectionCell(connection: SSOConnection)}
	<span class="connection">
		<span class="mark"
			><i class="ri-shield-keyhole-line" style:font-size="17px" aria-hidden="true"></i></span
		>
		<span class="names">
			<strong>{connection.name}</strong>
			<span class="protocol">
				{connection.protocol === 'saml' ? 'SAML 2.0' : 'OpenID Connect'}
			</span>
		</span>
	</span>
{/snippet}

{#snippet domainsCell(connection: SSOConnection)}
	<span class="domains">
		{#each connection.domains.slice(0, 3) as domain (domain)}
			<Code tone="quiet">{domain}</Code>
		{/each}
		{#if connection.domains.length > 3}
			<span class="more">+{connection.domains.length - 3}</span>
		{/if}
	</span>
{/snippet}

{#snippet usersCell(connection: SSOConnection)}
	{#if connection.users > 0}
		<span>{connection.users.toLocaleString()}</span>
	{:else}
		<span class="none">—</span>
	{/if}
{/snippet}

{#snippet statusCell(connection: SSOConnection)}
	<span class="status">
		{#if connection.is_enabled}
			<Badge tone="success">on</Badge>
		{:else}
			<Badge>off</Badge>
		{/if}
		{#if connection.enforce_domains}
			<Tag tone="info" small>enforced</Tag>
		{/if}
		{#if connection.show_on_login}
			<Tag small>on sign-in page</Tag>
		{/if}
		{#if certificateExpiring(connection)}
			<Tag tone="warning" small>certificate expiring</Tag>
		{/if}
		{#if connection.metadata_error}
			<Tag tone="danger" small>metadata read failed</Tag>
		{/if}
	</span>
{/snippet}

<DataTable
	{columns}
	rows={connections}
	{empty}
	{emptyHint}
	{emptyAction}
	{onOpen}
	label={(connection) => connection.name}
/>

<style>
	.connection {
		display: inline-flex;
		align-items: center;
		gap: var(--space-2);
		min-width: 0;
	}

	.mark {
		display: grid;
		place-items: center;
		flex-shrink: 0;
		width: 30px;
		height: 30px;
		border: 1px solid var(--color-secondary-alt);
		border-radius: var(--radius-lg);
		background: var(--color-surface-alt);
		color: var(--color-text-hint);
	}

	.names {
		display: flex;
		flex-direction: column;
		min-width: 0;
		line-height: 1.3;
	}

	.protocol {
		color: var(--color-text-hint);
		font-size: var(--font-size-md);
	}

	.domains,
	.status {
		display: inline-flex;
		align-items: center;
		flex-wrap: wrap;
		gap: var(--space-1);
	}

	.more,
	.none {
		color: var(--color-text-hint);
		font-size: var(--font-size-md);
	}
</style>
