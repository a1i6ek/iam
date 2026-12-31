<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { createQuery } from '@tanstack/svelte-query';
	import { pageTitle } from '#lib/brand.js';
	import type { SSOTab } from '#lib/components/sso/form.svelte.js';
	import SSOSettings from '#lib/components/sso/SSOSettings.svelte';
	import { can } from '#lib/permissions.js';
	import { ssoConnectionOptions } from '#lib/query/index.js';
	import type { PageData } from './$types';

	let { data }: { data: PageData } = $props();

	const query = createQuery(() => ssoConnectionOptions(data.connection));
	const connection = $derived(query.data);

	let tab = $derived<SSOTab>(data.tab);

	function show(value: SSOTab) {
		tab = value;

		const url = new URL(page.url.href);
		if (value === 'overview') url.searchParams.delete('tab');
		else url.searchParams.set('tab', value);

		// The same page, with only its query changed.
		// eslint-disable-next-line svelte/no-navigation-without-resolve
		void goto(url, { shallow: true, replace: true, state: page.state });
	}
</script>

<svelte:head><title>{pageTitle(connection.name)}</title></svelte:head>

<SSOSettings
	{connection}
	roles={data.roles}
	canReadRoles={data.canReadRoles}
	applications={data.applications}
	canReadApplications={data.canReadApplications}
	issuer={data.issuer}
	canWrite={can(data.admin, 'sso.write')}
	{tab}
	onTab={show}
/>
