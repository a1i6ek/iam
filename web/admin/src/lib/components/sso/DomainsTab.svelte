<script lang="ts">
	import { createMutation, useQueryClient } from '@tanstack/svelte-query';
	import { ssoApi, type SSOConnection } from '#lib/api/index.js';
	import { notify } from '#lib/components/common/index.js';
	import { FormSection } from '#lib/ui/index.js';
	import { keys } from '#lib/query/index.js';
	import DomainList from './DomainList.svelte';
	import DomainField from './DomainField.svelte';
	import type { SSOForm } from './form.svelte';

	type Props = { form: SSOForm; connection: SSOConnection; readOnly: boolean };

	let { form, connection, readOnly }: Props = $props();

	const queryClient = useQueryClient();

	const check = createMutation(() => ({
		mutationFn: (domain: string) => ssoApi.checkDomain(connection.id, domain),
		onSuccess: async ({ domain }) => {
			if (domain.proved && !domain.missing_since) notify.success(`${domain.domain} is proved`);
			else notify.error(null, `No matching TXT record at ${domain.record_name} yet`);
			await queryClient.invalidateQueries({ queryKey: keys.sso.all });
		},
		onError: (err: unknown) => notify.error(err, 'Could not check the domain')
	}));
</script>

<FormSection
	title="Email domains"
	description="The connection signs in only people whose address is at one of these, once the organisation has proved it holds the domain."
>
	{#if form.domains.length > 0}
		<DomainList
			domains={form.domains}
			proofs={connection.domain_proofs}
			{readOnly}
			checking={check.isPending ? check.variables : undefined}
			oncheck={(domain) => check.mutate(domain)}
			onremove={(domain) => (form.domains = form.domains.filter((one) => one !== domain))}
		/>
	{/if}
	{#if !readOnly}
		<DomainField bind:domains={form.domains} />
	{/if}
</FormSection>
