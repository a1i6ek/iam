<script lang="ts">
	import { resolve } from '$app/paths';
	import type { AdminPermission, AdminRole } from '#lib/api/index.js';
	import { Badge, Code } from '#lib/ui/index.js';
	import { byGroup, rolesGranting } from './permissions';

	type Props = {
		permissions: AdminPermission[];
		roles: AdminRole[];
		total: number;
	};

	let { permissions, roles, total }: Props = $props();

	const groups = $derived(byGroup(permissions));

	function holders(role: AdminRole): string {
		return `${resolve('/(panel)/admins')}?role=${role.id}`;
	}

	function grantedCount(role: AdminRole): number {
		return role.is_builtin ? total : role.permissions.length;
	}
</script>

<div class="scroll" data-ground="card">
	<table>
		<thead>
			<tr>
				<th scope="col" class="permission">Permission</th>
				{#each roles as role (role.id)}
					<th scope="col" class="role">
						<span class="role-name" title={role.description || role.name}>{role.name}</span>
						<span class="role-meta">
							<span class="granted-count">{grantedCount(role)} of {total}</span>
							<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -->
							<a href={holders(role)}>
								{role.admin_count}
								{role.admin_count === 1 ? 'admin' : 'admins'}
							</a>
						</span>
					</th>
				{/each}
				<th scope="col" class="count">Roles</th>
			</tr>
		</thead>

		{#each groups as [group, entries] (group)}
			<tbody>
				<tr class="group">
					<th scope="rowgroup" colspan={roles.length + 2}>
						{group}
						<span class="group-count">{entries.length}</span>
					</th>
				</tr>

				{#each entries as permission (permission.name)}
					{@const granting = rolesGranting(permission.name, roles)}
					<tr>
						<th scope="row" class="permission">
							<span class="name">
								<Code>{permission.name}</Code>
								{#if permission.scopable}
									<Badge tone="info" size="sm">per application</Badge>
								{/if}
							</span>
							<span class="description">{permission.description}</span>
						</th>

						{#each roles as role (role.id)}
							{@const granted = granting.includes(role)}
							<td class="cell" class:granted>
								{#if granted}
									<i class="ri-check-line" aria-hidden="true"></i>
									<span class="sr-only">{role.name} grants {permission.name}</span>
								{:else}
									<span class="none" aria-hidden="true">–</span>
									<span class="sr-only">{role.name} does not grant {permission.name}</span>
								{/if}
							</td>
						{/each}

						<td class="count">{granting.length}</td>
					</tr>
				{/each}
			</tbody>
		{/each}
	</table>
</div>

<style>
	.scroll {
		/* Holds the text for screen readers, which is placed absolutely. */
		position: relative;
		overflow: auto;
		border-radius: var(--radius-surface);
		background: var(--color-surface);
		box-shadow: var(--shadow-card);
	}

	table {
		font: var(--font-caption);
		width: 100%;
		border-collapse: separate;
		border-spacing: 0;
	}

	th,
	td {
		padding: var(--space-2) var(--space-3);
		border-bottom: var(--vk-border-width) solid var(--color-border);
		text-align: left;
		vertical-align: top;
	}

	thead th {
		position: sticky;
		top: 0;
		z-index: 1;
		background: var(--color-surface);
		font-weight: var(--font-weight-semibold);
		white-space: nowrap;
	}

	.permission {
		position: sticky;
		left: 0;
		min-width: 17rem;
		max-width: 24rem;
		background: var(--color-surface);
		font-weight: var(--font-weight-regular);
	}

	thead .permission {
		z-index: 2;
	}

	.role,
	.cell,
	.count {
		min-width: 5rem;
		text-align: center;
	}

	.role-name,
	.role-meta,
	.granted-count {
		display: block;
	}

	.role-meta {
		color: var(--color-text-hint);
		font-weight: var(--font-weight-regular);
	}

	.name {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2);
	}

	.description {
		display: block;
		margin-top: var(--space-1);
		color: var(--color-text-hint);
	}

	.group th {
		position: sticky;
		left: 0;
		background: var(--color-well);
		font-weight: var(--font-weight-semibold);
	}

	.group-count {
		margin-left: var(--space-2);
		color: var(--color-text-hint);
		font-weight: var(--font-weight-regular);
	}

	.cell {
		vertical-align: middle;
		color: var(--color-text-hint);
	}

	.cell.granted {
		font: var(--font-body);
		color: var(--color-success);
	}

	.count {
		vertical-align: middle;
		font-variant-numeric: tabular-nums;
	}
</style>
