<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { SocialProvider, SocialSpec } from '#lib/api/index.js';
	import { Badge, CellCode, CellCount, CellText, type Column, DataTable } from '#lib/ui/index.js';
	import { hostOf, missingFrom } from './providers';

	type Props = {
		emptyHint?: string;
		emptyAction?: Snippet;
		providers: SocialProvider[];
		kinds: SocialSpec[];
		onOpen: (provider: SocialProvider) => void;
		empty: string;
		selected?: string[];
		onSelect?: (ids: string[]) => void;
	};

	let { providers, kinds, onOpen, empty, selected, onSelect, emptyHint, emptyAction }: Props =
		$props();

	const columns: Column<SocialProvider>[] = [
		{ key: 'provider', label: 'Provider', min: '13rem', grow: true, cell: providerCell },
		{ key: 'client_id', label: 'Client ID', min: '16rem', cell: clientIdCell },
		{ key: 'host', label: 'Signs in at', min: '12rem', hideBelow: '64rem', cell: hostCell },
		{ key: 'status', label: 'Status', min: '9rem', cell: statusCell },
		{ key: 'accounts', label: 'Accounts', min: '6rem', align: 'end', cell: accountsCell }
	];

	function kindOf(provider: SocialProvider): SocialSpec | undefined {
		return kinds.find((kind) => kind.kind === provider.kind);
	}
</script>

{#snippet providerCell(provider: SocialProvider)}
	<CellText title={provider.name} detail={provider.slug} />
{/snippet}

{#snippet clientIdCell(provider: SocialProvider)}
	<CellCode value={provider.client_id} label={`${provider.name}'s client ID`} />
{/snippet}

{#snippet accountsCell(provider: SocialProvider)}
	<CellCount count={provider.identities} />
{/snippet}

{#snippet hostCell(provider: SocialProvider)}
	{@const kind = kindOf(provider)}
	{hostOf(kind?.custom ? provider.authorize_url : (kind?.authorize_url ?? ''))}
{/snippet}

{#snippet statusCell(provider: SocialProvider)}
	{@const missing = missingFrom(provider, kindOf(provider))}
	{#if missing}
		<Badge size="sm" tone="warning" dot>{missing}</Badge>
	{:else if provider.is_enabled}
		<Badge size="sm" tone="success" dot>Offered</Badge>
	{:else}
		<Badge size="sm" dot>Off</Badge>
	{/if}
{/snippet}

<DataTable
	{columns}
	rows={providers}
	{empty}
	{emptyHint}
	{emptyAction}
	onopen={onOpen}
	label={(provider) => `Edit ${provider.name}`}
	{selected}
	onselect={onSelect}
/>
