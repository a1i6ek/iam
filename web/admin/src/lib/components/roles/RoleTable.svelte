<script lang="ts">
	import type { Snippet } from 'svelte';
	import { resolve } from '$app/paths';
	import type { Application, Role, UserRoleRef } from '#lib/api/index.js';
	import { Badge, CellCount, CellTags, CellText, type Column, DataTable } from '#lib/ui/index.js';

	type Props = {
		empty?: string;
		emptyHint?: string;
		emptyAction?: Snippet;
		roles: Role[];
		showApplication?: boolean;
		applications: Application[];
		onOpen: (role: Role) => void;
		selected?: string[];
		onSelect?: (ids: string[]) => void;
	};

	let {
		roles,
		showApplication = false,
		applications,
		onOpen,
		selected,
		onSelect,
		empty = 'No roles match this.',
		emptyHint,
		emptyAction
	}: Props = $props();

	function label(included: UserRoleRef, from: Role): string {
		if (included.application_id === from.application_id) return included.name;
		if (included.application_id === null) return `Global / ${included.name}`;

		const app = applications.find((it) => it.id === included.application_id);
		return `${app?.name ?? '?'} / ${included.name}`;
	}

	const columns = $derived<Column<Role>[]>([
		{ key: 'name', label: 'Role', min: '16rem', grow: true, cell: nameCell },
		...(showApplication
			? [{ key: 'application', label: 'Application', min: '10rem', cell: applicationCell }]
			: []),
		{ key: 'includes', label: 'Includes', min: '12rem', cell: includesCell },
		{ key: 'users', label: 'Users', min: '6rem', align: 'end', cell: usersCell }
	]);

	function appName(role: Role): string {
		return applications.find((app) => app.id === role.application_id)?.name ?? '?';
	}

	function holders(role: Role): string {
		return `${resolve('/(panel)/users')}?role=${role.id}`;
	}
</script>

{#snippet nameCell(role: Role)}
	<CellText title={role.name} detail={role.description || undefined}>
		{#if role.is_default}
			<Badge size="sm">Default</Badge>
		{/if}
	</CellText>
{/snippet}

{#snippet applicationCell(role: Role)}
	{appName(role)}
{/snippet}

{#snippet includesCell(role: Role)}
	<CellTags tags={role.inherited_roles.map((inherited) => label(inherited, role))} />
{/snippet}

{#snippet usersCell(role: Role)}
	<CellCount count={role.user_count} href={holders(role)} />
{/snippet}

<DataTable
	{columns}
	rows={roles}
	{empty}
	{emptyHint}
	{emptyAction}
	onopen={onOpen}
	label={(role) => `Edit ${role.name}`}
	{selected}
	onselect={onSelect}
/>
