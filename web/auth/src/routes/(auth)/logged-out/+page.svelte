<script lang="ts">
	import { resolve } from '$app/paths';
	import { AuthCard } from '#lib/components/auth/index.js';
	import { PageTitle } from '#lib/components/common/index.js';
	import { Alert, Button } from '#lib/ui/index.js';
	import { useTranslator } from '#lib/i18n/index.js';
	import { nameOf } from '#lib/utils/app-name.js';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	const t = useTranslator();

	const app = $derived(data.application);
</script>

<PageTitle name={t('logged_out.head')} />

<AuthCard organization={data.organization} application={app} title={t('logged_out.title')}>
	<Alert tone="success">{t('logged_out.body')}</Alert>

	{#if app?.website_url}
		<Button block href={app.website_url}>{t('logged_out.return', { app: nameOf(app, t) })}</Button>
	{/if}

	{#snippet below()}
		<a href={resolve('login')}>{t('logged_out.sign_in')}</a>
	{/snippet}
</AuthCard>
