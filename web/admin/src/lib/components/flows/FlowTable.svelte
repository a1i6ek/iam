<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { LoginFlow } from '#lib/api/index.js';
	import { Badge, type Column, DataTable, Tag } from '#lib/components/ui/index.js';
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
		{ key: 'flow', label: 'Flow', min: '14rem', cell: flowCell },
		{ key: 'methods', label: 'Sign in with', min: '16rem', grow: true, cell: methodsCell },
		{ key: 'signups', label: 'Sign-ups', min: '7rem', cell: signupsCell },
		{ key: 'applications', label: 'Applications', min: '8rem', cell: applicationsCell },
		{ key: 'status', label: 'Status', min: '7rem', cell: statusCell }
	];
</script>

{#snippet flowCell(flow: LoginFlow)}
	<span class="names">
		<strong>{flow.name}</strong>
		<span class="slug">{flow.slug}</span>
	</span>
{/snippet}

{#snippet methodsCell(flow: LoginFlow)}
	<span class="methods">
		{#if !flow.allow_sign_in}
			<Badge tone="warning">Signing in closed</Badge>
		{:else}
			{#each methodsOf(flow.steps) as method (method)}
				<Tag small>{method}</Tag>
			{/each}
		{/if}
	</span>
{/snippet}

{#snippet signupsCell(flow: LoginFlow)}
	<span class:empty={!flow.allow_registration}>
		{flow.allow_registration ? 'Open' : 'Closed'}
	</span>
{/snippet}

{#snippet applicationsCell(flow: LoginFlow)}
	{#if flow.applications > 0}
		{flow.applications}
	{:else if flow.is_default}
		<span class="empty">everything else</span>
	{:else}
		<span class="empty">none</span>
	{/if}
{/snippet}

{#snippet statusCell(flow: LoginFlow)}
	{#if flow.is_default}
		<Tag tone="info" strong>Default</Tag>
	{:else if flow.is_enabled}
		<Badge tone="success">On</Badge>
	{:else}
		<Badge>Off</Badge>
	{/if}
{/snippet}

<DataTable
	{columns}
	rows={flows}
	{empty}
	{emptyHint}
	{emptyAction}
	{onOpen}
	label={(flow) => `Open ${flow.name}`}
/>

<style>
	.names {
		display: flex;
		flex-direction: column;
		min-width: 0;
		line-height: 1.3;
	}

	.slug {
		color: var(--color-text-hint);
		font-family: var(--font-family-mono);
		font-size: var(--font-size-md);
	}

	.methods {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-1);
	}

	.empty {
		color: var(--color-text-hint);
	}
</style>
