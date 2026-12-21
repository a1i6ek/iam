<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { Application, UserRecord } from '#lib/api/index.js';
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

	/* Only what tells people apart and says where they stand; every field,
	   way in and session is in the user's details, a click away. */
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
		{#snippet children(trigger)}
			<i
				{...trigger()}
				class={['proof', proof ? 'ri-checkbox-circle-fill yes' : 'ri-error-warning-line no']}
				role="img"
				aria-label={proof ? 'Verified' : 'Not verified'}
			></i>
		{/snippet}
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
		<span class="none">None</span>
	{/if}
{/snippet}

{#snippet phoneCell(user: UserRecord)}
	{#if user.phone}
		<span class="contact">
			<span class="value number">{user.phone}</span>
			{@render proved(user.is_phone_verified, 'Phone')}
		</span>
	{:else}
		<span class="none">None</span>
	{/if}
{/snippet}

{#snippet statusCell(user: UserRecord)}
	{#if user.delete_after}
		<Tag tone="warning" dot>Deletion scheduled</Tag>
	{:else if user.is_blocked}
		<Tag tone="danger" dot>Blocked</Tag>
	{:else if user.is_active}
		<Tag tone="success" dot>Active</Tag>
	{:else}
		<Tag tone="neutral" dot>Inactive</Tag>
	{/if}
{/snippet}

{#snippet rolesCell(user: UserRecord)}
	{@const roles = firstFew(user.roles ?? [])}
	{#if roles.shown.length > 0}
		<span class="roles">
			{#each roles.shown as role (role.id)}
				<Badge>{roleName(role)}</Badge>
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
		<span class="none">None</span>
	{/if}
{/snippet}

{#snippet lastLoginAtCell(user: UserRecord)}
	{#if user.last_login_at}
		<Time value={user.last_login_at} relative />
	{:else}
		<span class="none">Never</span>
	{/if}
{/snippet}

{#snippet idCell(user: UserRecord)}
	<!-- Copying the ID is not opening the user. -->
	<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
	<span class="id" onclick={(event) => event.stopPropagation()}>
		<Code tone="quiet" title={user.id}>{shortId(user.id)}</Code>
		<CopyButton value={user.id} label={`${identifierOf(user)}'s ID`} />
	</span>
{/snippet}

<DataTable
	{columns}
	rows={users}
	{empty}
	{emptyHint}
	{emptyAction}
	{onOpen}
	label={(user) => `Open ${identifierOf(user)}`}
	{selected}
	{onSelect}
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
		color: var(--ds-icon-success);
	}

	.no {
		color: var(--ds-icon-subtlest);
	}

	.roles {
		display: inline-flex;
		align-items: center;
		gap: var(--space-1);
	}

	.more {
		color: var(--color-text-hint);
		font-weight: var(--font-weight-semibold);
	}

	.none {
		color: var(--color-text-disabled);
	}

	.id {
		display: inline-flex;
		align-items: center;
		gap: var(--space-1);
	}
</style>
