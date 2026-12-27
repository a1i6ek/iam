<script lang="ts">
	import { resolve } from '$app/paths';
	import { pageTitle } from '#lib/brand.js';
	import { adminPermissionsOptions, adminRolesOptions } from '#lib/query/index.js';
	import { createQuery } from '@tanstack/svelte-query';
	import {
		Card,
		Badge,
		Button,
		EmptyState,
		PageHeader,
		SearchInput,
		Select,
		Toolbar
	} from '#lib/ui/index.js';
	import PermissionMatrix from '#lib/components/admins/PermissionMatrix.svelte';
	import { byGroup, matchingPermissions } from '#lib/components/admins/permissions.js';
	import { debounce, setSearchParams } from '#lib/utils/url.js';
	import type { PageData } from './$types';

	let { data }: { data: PageData } = $props();

	const roles = createQuery(() => adminRolesOptions('', data.roles));
	const catalog = createQuery(() => adminPermissionsOptions(data.catalog));

	let search = $derived(data.search);
	const debounced = debounce(() => setSearchParams({ search }));

	const role = $derived(roles.data.find((candidate) => candidate.id === data.role));
	const shown = $derived(matchingPermissions(catalog.data, data.search, role));

	const groups = $derived(byGroup(catalog.data).length);
	const scopable = $derived(catalog.data.filter((permission) => permission.scopable).length);
	const roleOptions = $derived(roles.data.map((each) => ({ value: each.id, label: each.name })));
</script>

<svelte:head><title>{pageTitle('Permissions')}</title></svelte:head>

<PageHeader
	title="Permissions"
	count={catalog.data.length}
	description="Every permission an admin role can grant, and which roles grant it. The catalog is fixed by the server; roles choose from it. A built-in role grants everything."
>
	{#snippet meta()}
		<Badge>{groups} groups</Badge>
		<Badge tone="info">{scopable} per application</Badge>
		<Badge>{roles.data.length} roles</Badge>
	{/snippet}

	{#snippet actions()}
		<Button href={resolve('/(panel)/admin-roles')} variant="outline" icon="ri-shield-keyhole-line">
			Manage admin roles
		</Button>
	{/snippet}
</PageHeader>

<Toolbar>
	<SearchInput
		label="Search permissions"
		placeholder="Search name, group or description…"
		bind:value={search}
		onsubmit={() => setSearchParams({ search })}
		oninput={debounced}
	/>

	<div class="select">
		<Select
			look="inline"
			label="Granted by"
			value={data.role}
			options={roleOptions}
			placeholder="Any role"
			clearable
			onchange={(id) => setSearchParams({ role: id })}
		/>
	</div>
</Toolbar>

{#if shown.length > 0}
	<PermissionMatrix permissions={shown} roles={roles.data} total={catalog.data.length} />
{:else}
	<Card>
		<EmptyState icon="ri-shield-keyhole-line" title="No permissions match this.">
			Try other words, or clear the search and the role.
			{#snippet actions()}
				<Button variant="outline" onclick={() => setSearchParams({ search: '', role: '' })}>
					Clear search and filters
				</Button>
			{/snippet}
		</EmptyState>
	</Card>
{/if}

<style>
	.select {
		min-width: 15rem;
	}
</style>
