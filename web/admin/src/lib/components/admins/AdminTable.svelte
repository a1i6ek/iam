<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { AdminRecord, AdminStatus } from '#lib/api/index.js';
	import {
		Badge,
		CellText,
		Code,
		type Column,
		CopyButton,
		DataTable,
		firstFew,
		shortId,
		Tag,
		Time,
		Tooltip
	} from '#lib/components/ui/index.js';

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

	const tones: Record<AdminStatus, 'success' | 'danger' | 'neutral'> = {
		active: 'success',
		suspended: 'danger',
		disabled: 'danger',
		invited: 'neutral'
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
			<Badge>you</Badge>
		{/if}
	</CellText>
{/snippet}

{#snippet statusCell(admin: AdminRecord)}
	<Badge tone={tones[admin.status]}>{admin.status}</Badge>
{/snippet}

{#snippet mfaCell(admin: AdminRecord)}
	{#if admin.mfa_enabled}
		<Tag tone="success" dot strong>on</Tag>
	{:else}
		<Tag dot>off</Tag>
	{/if}
{/snippet}

{#snippet rolesCell(admin: AdminRecord)}
	{@const roles = firstFew(admin.assignments)}
	{#if roles.shown.length > 0}
		<span class="badges">
			{#each roles.shown as assignment (assignment.id)}
				<Badge verbatim tone={assignment.role.name === 'super_admin' ? 'success' : 'neutral'}>
					{assignment.role.name}
					{#if assignment.application}
						<span class="scope">in {assignment.application.name}</span>
					{/if}
				</Badge>
			{/each}
			{#if roles.more.length > 0}
				<Tooltip label={roles.more.map(roleName).join(', ')}>
					{#snippet children(trigger)}
						<span class="more" {...trigger()}>+{roles.more.length}</span>
					{/snippet}
				</Tooltip>
			{/if}
		</span>
	{:else}
		<span class="empty">None</span>
	{/if}
{/snippet}

{#snippet lastLoginAtCell(admin: AdminRecord)}
	{#if admin.last_login_at}
		<Time value={admin.last_login_at} relative />
	{:else}
		<span class="empty">Never</span>
	{/if}
{/snippet}

{#snippet idCell(admin: AdminRecord)}
	<!-- Copying the ID is not opening the administrator. -->
	<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
	<span class="id" onclick={(event) => event.stopPropagation()}>
		<Code tone="quiet" title={admin.id}>{shortId(admin.id)}</Code>
		<CopyButton value={admin.id} label={`${admin.email}'s ID`} />
	</span>
{/snippet}

<DataTable
	{columns}
	rows={admins}
	{empty}
	{emptyHint}
	{emptyAction}
	{onOpen}
	label={(admin) => `Edit ${admin.email}`}
	{selected}
	{onSelect}
/>

<style>
	.badges {
		display: inline-flex;
		align-items: center;
		gap: var(--space-1);
	}

	.scope {
		margin-left: var(--nudge-4);
		opacity: 0.65;
	}

	.more {
		color: var(--color-text-hint);
		font-weight: var(--font-weight-semibold);
	}

	.empty {
		color: var(--color-text-disabled);
	}

	.id {
		display: inline-flex;
		align-items: center;
		gap: var(--space-1);
	}
</style>
