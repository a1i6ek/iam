<script lang="ts">
	import { ConnectedApplication, ConnectedAppsEmpty } from '#lib/components/account/index.js';
	import { PageTitle } from '#lib/components/common/index.js';
	import { PageHeader, Stack } from '#lib/ui/index.js';
	import { useTranslator } from '#lib/i18n/index.js';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	const t = useTranslator();
</script>

<PageTitle name={t('apps.head')} />

<Stack gap="lg">
	<PageHeader title={t('apps.title')} description={t('apps.subtitle')} />

	{#each data.applications as application (application.client_id)}
		<ConnectedApplication {application} timezone={data.timezone} />
	{:else}
		<ConnectedAppsEmpty />
	{/each}
</Stack>
