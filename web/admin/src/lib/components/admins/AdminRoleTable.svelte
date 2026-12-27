<script lang="ts">
	import type { Snippet } from 'svelte';
	import { resolve } from '$app/paths';
	import type { AdminRole } from '#lib/api/index.js';
	import { shortId } from '#lib/components/common/index.js';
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

	function holders(role: AdminRole): string {
		return `${resolve('/(panel)/admins')}?role=${role.id}`;
	}
</script>

{#snippet nameCell(role: AdminRole)}
	<CellText title={role.name} detail={role.description || undefined}>
		{#if role.is_builtin}
			<Badge size="sm">Built-in</Badge>
		{/if}
	</CellText>
{/snippet}

{#snippet permissionsCell(role: AdminRole)}
	{#if role.is_builtin}
		Everything
	{:else}
		<CellTags tags={role.permissions} mono />
	{/if}
{/snippet}

{#snippet adminsCell(role: AdminRole)}
	<CellCount count={role.admin_count} href={holders(role)} />
{/snippet}

{#snippet idCell(role: AdminRole)}
	<CellCode value={role.id} shown={shortId(role.id)} label={`${role.name}'s ID`} />
{/snippet}

<DataTable
	{columns}
	rows={roles}
	{empty}
	{emptyHint}
	{emptyAction}
	onopen={onOpen}
	label={(role) => `Open ${role.name}`}
	{selected}
	onselect={onSelect}
/>
