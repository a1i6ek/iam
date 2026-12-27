<script lang="ts">
	import { PasswordForm, SessionList, TwoStepPanel } from '#lib/components/account/index.js';
	import { PageTitle } from '#lib/components/common/index.js';
	import { PageHeader, Stack } from '#lib/ui/index.js';
	import { useTranslator } from '#lib/i18n/index.js';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	const t = useTranslator();
</script>

<PageTitle name={t('security.head')} />

<Stack gap="lg">
	<PageHeader title={t('security.title')} description={t('security.subtitle')} />
	<PasswordForm />
	{#if data.twoStep.offered || data.twoStep.enabled}
		<TwoStepPanel twoStep={data.twoStep} timezone={data.timezone} />
	{/if}
	<SessionList sessions={data.sessions} timezone={data.timezone} />
</Stack>
