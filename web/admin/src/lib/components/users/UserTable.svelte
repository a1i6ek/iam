<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { Application, UserRecord } from '#lib/api/index.js';
	import { shortId, Time } from '#lib/components/common/index.js';
	import {
		Badge,
		CellCode,
		CellEmpty,
		CellTags,
		CellText,
		type Column,
		DataTable,
		Tooltip
	} from '#lib/ui/index.js';
	import { identifierOf } from '#lib/utils/format.js';
	import { nameOf } from './table';

	type Props = {
		empty?: string;
		emptyHint?: string;
		emptyAction?: Snippet;
		users: UserRecord[];
		applications: Application[];
		onOpen: (user: UserRecord) => void;
		selected?: string[];
		onSelect?: (ids: string[]) => void;
	};

	let {
		users,
		applications,
		onOpen,
		selected,
		onSelect,
		empty = 'No users match this.',
		emptyHint,
		emptyAction
	}: Props = $props();

	const appNames = $derived(new Map(applications.map((app) => [app.id, app.name])));

	const columns: Column<UserRecord>[] = [
		{ key: 'user', label: 'User', min: '14rem', grow: true, cell: userCell },
		{ key: 'email', label: 'Email', min: '14rem', cell: emailCell },
		{ key: 'phone', label: 'Phone', min: '10rem', cell: phoneCell },
		{ key: 'status', label: 'Status', min: '7rem', cell: statusCell },
		{ key: 'roles', label: 'Roles', min: '10rem', hideBelow: '64rem', cell: rolesCell },
		{
			key: 'last_login_at',
			label: 'Last sign-in',
			min: '8rem',
			hideBelow: '80rem',
			cell: lastLoginAtCell
		},
		{ key: 'id', label: 'ID', min: '9rem', hideBelow: '80rem', cell: idCell }
	];

	function roleName(role: UserRecord['roles'][number]): string {
		const app = role.application_id ? (appNames.get(role.application_id) ?? '?') : '';
		return app ? `${app} / ${role.name}` : role.name;
	}
</script>

{#snippet proved(proof: boolean, what: string)}
	<Tooltip label={proof ? `${what} verified` : `${what} not verified`}>
		<i
			class={['proof', proof ? 'ri-checkbox-circle-fill yes' : 'ri-error-warning-line no']}
			role="img"
			aria-label={proof ? 'Verified' : 'Not verified'}
		></i>
	</Tooltip>
{/snippet}

{#snippet userCell(user: UserRecord)}
	<CellText title={nameOf(user)} detail={user.username ? `@${user.username}` : undefined} />
{/snippet}

{#snippet emailCell(user: UserRecord)}
	{#if user.email}
		<span class="contact">
			<span class="value" title={user.email}>{user.email}</span>
			{@render proved(user.is_email_verified, 'Email')}
		</span>
	{:else}
		<CellEmpty />
	{/if}
{/snippet}

{#snippet phoneCell(user: UserRecord)}
	{#if user.phone}
		<span class="contact">
			<span class="value number">{user.phone}</span>
			{@render proved(user.is_phone_verified, 'Phone')}
		</span>
	{:else}
		<CellEmpty />
	{/if}
{/snippet}

{#snippet statusCell(user: UserRecord)}
	{#if user.delete_after}
		<Badge size="sm" tone="warning" dot>Deletion scheduled</Badge>
	{:else if user.is_blocked}
		<Badge size="sm" tone="danger" dot>Blocked</Badge>
	{:else if user.is_active}
		<Badge size="sm" tone="success" dot>Active</Badge>
	{:else}
		<Badge size="sm" tone="neutral" dot>Inactive</Badge>
	{/if}
{/snippet}

{#snippet rolesCell(user: UserRecord)}
	<CellTags tags={(user.roles ?? []).map(roleName)} />
{/snippet}

{#snippet lastLoginAtCell(user: UserRecord)}
	{#if user.last_login_at}
		<Time value={user.last_login_at} relative />
	{:else}
		<CellEmpty label="Never" />
	{/if}
{/snippet}

{#snippet idCell(user: UserRecord)}
	<CellCode value={user.id} shown={shortId(user.id)} label={`${identifierOf(user)}'s ID`} />
{/snippet}

<DataTable
	{columns}
	rows={users}
	{empty}
	{emptyHint}
	{emptyAction}
	onopen={onOpen}
	label={(user) => `Open ${identifierOf(user)}`}
	{selected}
	onselect={onSelect}
/>

<style>
	.contact {
		display: inline-flex;
		align-items: center;
		gap: var(--space-1);
		max-width: 18rem;
	}

	.value {
		overflow: hidden;
		text-overflow: ellipsis;
	}

	.number {
		font-variant-numeric: tabular-nums;
	}

	.proof {
		flex: none;
		font-size: var(--icon-md);
		line-height: 1;
	}

	.yes {
		color: var(--color-success);
	}

	.no {
		color: var(--color-text-hint);
	}
</style>
