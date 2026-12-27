<script lang="ts">
	import {
		AccountDeletion,
		AccountDetails,
		ProfileForm,
		ProfileIntro
	} from '#lib/components/account/index.js';
	import { PageTitle } from '#lib/components/common/index.js';
	import { Stack } from '#lib/ui/index.js';
	import { useTranslator } from '#lib/i18n/index.js';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	const t = useTranslator();
</script>

<PageTitle name={t('profile.head')} />

<Stack gap="lg">
	<ProfileIntro user={data.user} twoStep={data.twoStep} />
	<ProfileForm user={data.user} mayChangeEmail={data.login?.allow_email_change ?? false} />
	<AccountDetails user={data.user} connections={data.connections} timezone={data.timezone} />
	<AccountDeletion user={data.user} timezone={data.timezone} />
</Stack>
