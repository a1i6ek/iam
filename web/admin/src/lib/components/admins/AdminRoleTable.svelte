<script lang="ts">
	import type { Snippet } from 'svelte';
	import { resolve } from '$app/paths';
	import type { AdminRole } from '#lib/api/index.js';
	import {
		Badge,
		CellText,
		Code,
		DataTable,
		shortId,
		Tag,
		type Column
	} from '#lib/components/ui/index.js';

	type Props = {
		empty?: string;
		emptyHint?: string;
		emptyAction?: Snippet;
		roles: AdminRole[];
		onOpen: (role: AdminRole) => void;
		selected: string[];
		onSelect: (ids: string[]) => void;
	};

	let {
		roles,
		onOpen,
		selected,
		onSelect,
		empty = 'No admin roles match this.',
		emptyHint,
		emptyAction
	}: Props = $props();

	const columns: Column<AdminRole>[] = [
		{ key: 'name', label: 'Role', min: '16rem', grow: true, cell: nameCell },
		{ key: 'permissions', label: 'Permissions', min: '16rem', cell: permissionsCell },
		{ key: 'admins', label: 'Administrators', min: '8rem', align: 'end', cell: adminsCell },
		{ key: 'id', label: 'ID', min: '7rem', hideBelow: '80rem', cell: idCell }
	];

	const SHOWN = 3;

	function holders(role: AdminRole): string {
		return `${resolve('/(panel)/admins')}?role=${role.id}`;
	}
</script>

{#snippet nameCell(role: AdminRole)}
	<CellText title={role.name} detail={role.description || undefined} mono>
		{#if role.is_builtin}
			<Badge tone="success">built in</Badge>
		{/if}
	</CellText>
{/snippet}

{#snippet permissionsCell(role: AdminRole)}
	<span class="badges">
		{#if role.is_builtin}
			<Badge tone="success">everything</Badge>
		{:else}
			{#each role.permissions.slice(0, SHOWN) as permission (permission)}
				<Tag small mono>{permission}</Tag>
			{:else}
				<span class="empty">none</span>
			{/each}
			{#if role.permissions.length > SHOWN}
				<span class="more">+{role.permissions.length - SHOWN} more</span>
			{/if}
		{/if}
	</span>
{/snippet}

{#snippet adminsCell(role: AdminRole)}
	<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -->
	<a class="count" href={holders(role)} onclick={(event) => event.stopPropagation()}>
		{role.admin_count}
	</a>
{/snippet}

{#snippet idCell(role: AdminRole)}
	<Code tone="quiet" title={role.id}>{shortId(role.id)}</Code>
{/snippet}

<DataTable
	{columns}
	rows={roles}
	{empty}
	{emptyHint}
	{emptyAction}
	{onOpen}
	label={(role) => `Open ${role.name}`}
	{selected}
	{onSelect}
/>

<style>
	.badges {
		display: inline-flex;
		align-items: center;
		gap: var(--space-1);
	}

	.empty {
		color: var(--color-text-disabled);
		font-size: var(--font-size-md);
	}

	.more {
		color: var(--color-text-hint);
		font-size: var(--font-size-md);
	}

	.count {
		color: var(--color-text);
		font-family: var(--font-family-mono);
		font-size: var(--font-size-md);
		text-decoration: underline;
		text-decoration-color: var(--color-border);
		text-underline-offset: 3px;
	}

	.count:hover {
		text-decoration-color: currentcolor;
	}
</style>
