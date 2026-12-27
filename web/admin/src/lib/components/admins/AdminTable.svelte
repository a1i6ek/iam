<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { AdminRecord, AdminStatus } from '#lib/api/index.js';
	import { shortId, Time } from '#lib/components/common/index.js';
	import {
		Badge,
		CellCode,
		CellEmpty,
		CellTags,
		CellText,
		type Column,
		DataTable
	} from '#lib/ui/index.js';

	type Props = {
		empty?: string;
		emptyHint?: string;
		emptyAction?: Snippet;
		admins: AdminRecord[];
		self: string;
		onOpen: (admin: AdminRecord) => void;
		selected: string[];
		onSelect: (ids: string[]) => void;
	};

	let {
		admins,
		self,
		onOpen,
		selected,
		onSelect,
		empty = 'No administrators match this.',
		emptyHint,
		emptyAction
	}: Props = $props();

	const columns: Column<AdminRecord>[] = [
		{ key: 'admin', label: 'Administrator', min: '16rem', grow: true, cell: adminCell },
		{ key: 'status', label: 'Status', min: '8rem', cell: statusCell },
		{ key: 'mfa', label: 'Two-factor', min: '8rem', cell: mfaCell },
		{ key: 'roles', label: 'Roles', min: '12rem', hideBelow: '64rem', cell: rolesCell },
		{
			key: 'last_login_at',
			label: 'Last sign-in',
			min: '8rem',
			hideBelow: '80rem',
			cell: lastLoginAtCell
		},
		{ key: 'id', label: 'ID', min: '9rem', hideBelow: '80rem', cell: idCell }
	];

	const statuses: Record<
		AdminStatus,
		{ label: string; tone: 'success' | 'danger' | 'warning' | 'neutral' }
	> = {
		active: { label: 'Active', tone: 'success' },
		suspended: { label: 'Suspended', tone: 'danger' },
		disabled: { label: 'Disabled', tone: 'neutral' },
		invited: { label: 'Invited', tone: 'warning' }
	};

	function roleName(assignment: AdminRecord['assignments'][number]): string {
		const scope = assignment.application ? ` in ${assignment.application.name}` : '';
		return `${assignment.role.name}${scope}`;
	}
</script>

{#snippet adminCell(admin: AdminRecord)}
	<CellText
		title={admin.full_name || admin.email}
		detail={admin.full_name ? admin.email : undefined}
	>
		{#if admin.id === self}
			<Badge size="sm">You</Badge>
		{/if}
	</CellText>
{/snippet}

{#snippet statusCell(admin: AdminRecord)}
	<Badge size="sm" tone={statuses[admin.status].tone} dot>{statuses[admin.status].label}</Badge>
{/snippet}

{#snippet mfaCell(admin: AdminRecord)}
	<Badge size="sm" tone={admin.mfa_enabled ? 'success' : 'neutral'} dot>
		{admin.mfa_enabled ? 'On' : 'Off'}
	</Badge>
{/snippet}

{#snippet rolesCell(admin: AdminRecord)}
	<CellTags tags={admin.assignments.map(roleName)} />
{/snippet}

{#snippet lastLoginAtCell(admin: AdminRecord)}
	{#if admin.last_login_at}
		<Time value={admin.last_login_at} relative />
	{:else}
		<CellEmpty label="Never" />
	{/if}
{/snippet}

{#snippet idCell(admin: AdminRecord)}
	<CellCode value={admin.id} shown={shortId(admin.id)} label={`${admin.email}'s ID`} />
{/snippet}

<DataTable
	{columns}
	rows={admins}
	{empty}
	{emptyHint}
	{emptyAction}
	onopen={onOpen}
	label={(admin) => `Edit ${admin.email}`}
	{selected}
	onselect={onSelect}
/>
