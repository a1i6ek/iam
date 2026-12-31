<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { createQuery, useQueryClient } from '@tanstack/svelte-query';
	import type { SSOConnection } from '#lib/api/index.js';
	import { pageTitle } from '#lib/brand.js';
	import {
		Card,
		Button,
		EmptyState,
		IconButton,
		PageHeader,
		SearchInput,
		ShowMore,
		Toolbar
	} from '#lib/ui/index.js';
	import SSOTable from '#lib/components/sso/SSOTable.svelte';
	import { can } from '#lib/permissions.js';
	import { firstPage, keys, LIST_PAGE_SIZE, ssoOptions } from '#lib/query/index.js';
	import type { PageData } from './$types';

	let { data }: { data: PageData } = $props();

	const queryClient = useQueryClient();

	const list = createQuery(() => ssoOptions({ connections: data.connections }));

	const canWrite = $derived(can(data.admin, 'sso.write'));

	let search = $state('');

	const visible = $derived.by(() => {
		const term = search.trim().toLowerCase();
		if (term === '') return list.data.connections;

		return list.data.connections.filter((connection) =>
			[connection.name, connection.slug, ...connection.domains].some((value) =>
				value.toLowerCase().includes(term)
			)
		);
	});

	let shown = $derived(firstPage(search));
	const rows = $derived(visible.slice(0, shown));

	function open(connection: SSOConnection) {
		void goto(resolve('/(panel)/sso/[id]', { id: connection.id }));
	}

	let refreshing = $state(false);

	async function refresh() {
		refreshing = true;

		try {
			await Promise.all([
				queryClient.invalidateQueries({ queryKey: keys.sso.all }),
				new Promise((done) => setTimeout(done, 400))
			]);
		} finally {
			refreshing = false;
		}
	}
</script>

<svelte:head><title>{pageTitle('SSO integrations')}</title></svelte:head>

<PageHeader
	title="SSO integrations"
	count={list.data.connections.length}
	description="Let an organisation’s people sign in with their work account, through its own identity provider. Each connection holds the email domains the organisation has proved, and says what its people reach here."
>
	{#snippet secondary()}
		<IconButton
			icon="ri-refresh-line"
			label="Refresh the data"
			onclick={refresh}
			loading={refreshing}
			disabled={refreshing}
		/>
	{/snippet}

	{#snippet actions()}
		{#if canWrite}
			<Button icon="ri-add-line" href={resolve('/(panel)/sso/new')}>New connection</Button>
		{/if}
	{/snippet}
</PageHeader>

{#if list.data.connections.length === 0}
	<Card>
		<EmptyState icon="ri-building-2-line" title="No identity providers connected yet" size="lg">
			Connect a company’s identity provider, such as Okta, Microsoft Entra ID or Google Workspace,
			and its people sign in with their work account.

			{#snippet actions()}
				{#if canWrite}
					<Button icon="ri-add-line" href={resolve('/(panel)/sso/new')}>New connection</Button>
				{/if}
			{/snippet}
		</EmptyState>
	</Card>
{:else}
	<Toolbar>
		<SearchInput
			label="Search"
			placeholder="Search name, identifier or domain…"
			bind:value={search}
		/>
	</Toolbar>

	<SSOTable
		connections={rows}
		onOpen={open}
		empty="No connections match this."
		emptyHint="Try other words, or clear the search."
	>
		{#snippet emptyAction()}
			<Button variant="outline" onclick={() => (search = '')}>Clear search</Button>
		{/snippet}
	</SSOTable>

	{#if visible.length > shown}
		<ShowMore {shown} total={visible.length} onclick={() => (shown += LIST_PAGE_SIZE)} />
	{/if}
{/if}
