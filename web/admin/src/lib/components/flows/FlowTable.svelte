<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { LoginFlow } from '#lib/api/index.js';
	import {
		Badge,
		CellCount,
		CellEmpty,
		CellTags,
		CellText,
		type Column,
		DataTable
	} from '#lib/ui/index.js';
	import { methodsOf } from './steps';

	type Props = {
		emptyHint?: string;
		emptyAction?: Snippet;
		flows: LoginFlow[];
		onOpen: (flow: LoginFlow) => void;
		empty: string;
	};

	let { flows, onOpen, empty, emptyHint, emptyAction }: Props = $props();

	const columns: Column<LoginFlow>[] = [
		{ key: 'flow', label: 'Flow', min: '14rem', grow: true, cell: flowCell },
		{ key: 'methods', label: 'Sign in with', min: '16rem', cell: methodsCell },
		{ key: 'signups', label: 'Sign-ups', min: '7rem', cell: signupsCell },
		{ key: 'status', label: 'Status', min: '7rem', cell: statusCell },
		{
			key: 'applications',
			label: 'Applications',
			min: '8rem',
			align: 'end',
			cell: applicationsCell
		}
	];
</script>

{#snippet flowCell(flow: LoginFlow)}
	<CellText title={flow.name} detail={flow.slug} />
{/snippet}

{#snippet methodsCell(flow: LoginFlow)}
	{#if flow.allow_sign_in}
		<CellTags tags={methodsOf(flow.steps)} few={4} />
	{:else}
		<Badge size="sm" tone="warning">Signing in closed</Badge>
	{/if}
{/snippet}

{#snippet signupsCell(flow: LoginFlow)}
	{flow.allow_registration ? 'Open' : 'Closed'}
{/snippet}

{#snippet applicationsCell(flow: LoginFlow)}
	{#if flow.applications === 0 && flow.is_default}
		<CellEmpty label="Everything else" />
	{:else}
		<CellCount count={flow.applications} />
	{/if}
{/snippet}

{#snippet statusCell(flow: LoginFlow)}
	{#if flow.is_default}
		<Badge size="sm" tone="info" dot>Default</Badge>
	{:else if flow.is_enabled}
		<Badge size="sm" tone="success" dot>On</Badge>
	{:else}
		<Badge size="sm" dot>Off</Badge>
	{/if}
{/snippet}

<DataTable
	{columns}
	rows={flows}
	{empty}
	{emptyHint}
	{emptyAction}
	onopen={onOpen}
	label={(flow) => `Open ${flow.name}`}
/>
