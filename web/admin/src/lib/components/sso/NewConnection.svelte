<script lang="ts">
	import { enhance } from '$app/forms';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { useQueryClient } from '@tanstack/svelte-query';
	import type { SSOConnection } from '#lib/api/index.js';
	import { notify } from '#lib/components/common/index.js';
	import { submit } from '#lib/forms.js';
	import { keys } from '#lib/query/index.js';
	import {
		Button,
		FieldGrid,
		FormSection,
		Note,
		PageContainer,
		PageHeader,
		Radio,
		TextField
	} from '#lib/ui/index.js';
	import DomainField from './DomainField.svelte';
	import DomainList from './DomainList.svelte';
	import { SSOForm } from './form.svelte';
	import GiveProvider from './GiveProvider.svelte';
	import ProviderFields from './ProviderFields.svelte';

	type Props = { issuer: string };

	let { issuer }: Props = $props();

	const queryClient = useQueryClient();
	const form = new SSOForm();
	let saving = $state(false);

	const create = submit<{ connection: SSOConnection }>({
		input: () => [form.toInput(true)],
		when: () => !form.missing && !saving,
		pending: (busy) => (saving = busy),
		done: async ({ connection }) => {
			notify.success(`${connection.name} created. Next, prove its domain.`);
			await queryClient.invalidateQueries({ queryKey: keys.sso.list });
			await goto(resolve('/(panel)/sso/[id]', { id: connection.id }));
		},
		failed: (err) => notify.error(err, 'Could not create this connection')
	});
</script>

<PageContainer>
	<PageHeader
		title="New SSO connection"
		trail={[{ label: 'SSO integrations', href: resolve('/(panel)/sso') }]}
		description="Connect an organisation’s identity provider. It starts off, and signs nobody in until its domain is proved and you turn it on."
	/>

	<form method="POST" action="/actions/sso?/create" novalidate use:enhance={create}>
		<div>
			<FormSection
				title="Organisation"
				description="Whose people sign in, and what the provider speaks."
			>
				<FieldGrid>
					<TextField
						label="Name"
						bind:value={form.name}
						placeholder="Acme"
						hint={`Shown as “Continue with ${form.name.trim() || 'Acme'}”.`}
						required
					/>
					<TextField
						label="Identifier"
						bind:value={form.slug}
						placeholder={form.identifier || 'acme'}
						hint="Part of the addresses below, so it cannot change later."
					/>
				</FieldGrid>
				<fieldset>
					<legend class="sr-only">Protocol</legend>
					<Radio
						name="protocol"
						value="oidc"
						label="OpenID Connect"
						description="Okta, Microsoft Entra ID, Google Workspace, Keycloak. The simpler one where the provider offers both."
						bind:group={form.protocol}
					/>
					<Radio
						name="protocol"
						value="saml"
						label="SAML 2.0"
						description="ADFS, Shibboleth, OneLogin and other enterprise providers."
						bind:group={form.protocol}
					/>
				</fieldset>
			</FormSection>

			<FormSection
				title="Email domains"
				description="Only people with an address at these sign in through it. You get a DNS record to prove each one after this step."
			>
				{#if form.domains.length > 0}
					<DomainList
						domains={form.domains}
						onremove={(domain) => (form.domains = form.domains.filter((one) => one !== domain))}
					/>
				{/if}
				<DomainField bind:domains={form.domains} />
			</FormSection>

			<GiveProvider
				connection={null}
				{issuer}
				protocol={form.protocol}
				identifier={form.identifier}
			/>
			<ProviderFields {form} />
		</div>

		<div class="actions">
			{#if form.missing}<Note>{form.missing.text}</Note>{/if}
			<Button variant="outline" href={resolve('/(panel)/sso')}>Cancel</Button>
			<Button type="submit" loading={saving} disabled={saving || form.missing !== null}>
				Create connection
			</Button>
		</div>
	</form>
</PageContainer>

<style>
	form {
		display: flex;
		flex-direction: column;
		gap: var(--space-5);
	}

	fieldset {
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
		margin: 0;
		padding: 0;
		border: 0;
	}

	.actions {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: flex-end;
		gap: var(--space-2) var(--space-3);
	}
</style>
