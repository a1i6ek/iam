<script lang="ts">
	import { resolve } from '$app/paths';
	import { AuthCard } from '#lib/components/auth/index.js';
	import { Alert, LinkButton, PageTitle } from '#lib/components/ui/index.js';
	import { useTranslator } from '#lib/i18n/index.js';
	import { supportLinks } from '#lib/utils/legal.js';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	const t = useTranslator();

	const support = $derived(supportLinks(data.organization));
</script>

<PageTitle name={t('blocked.head')} />

<AuthCard
	organization={data.organization}
	title={t('blocked.title')}
	subtitle={t('blocked.subtitle')}
>
	<Alert tone="danger">
		{support.length > 0 ? t('blocked.body_support') : t('blocked.body')}
	</Alert>

	<LinkButton block variant="outline" href={resolve('/(auth)/login')}>
		{t('blocked.sign_in')}
	</LinkButton>
</AuthCard>
