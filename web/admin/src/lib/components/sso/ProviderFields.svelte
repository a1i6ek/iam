<script module lang="ts">
	const nameIdFormats = [
		{ value: 'email', label: 'Email address' },
		{ value: 'persistent', label: 'Persistent' },
		{ value: 'unspecified', label: 'Unspecified' }
	];
</script>

<script lang="ts">
	import { messageOf, ssoApi, type SSOTestResult } from '#lib/api/index.js';
	import {
		Alert,
		Button,
		FieldGrid,
		FormSection,
		PasswordField,
		Select,
		SwitchField,
		Textarea,
		TextField
	} from '#lib/ui/index.js';
	import type { SSOForm } from './form.svelte';

	type Props = {
		form: SSOForm;
		hasSecret?: boolean;
		readOnly?: boolean;
	};

	let { form, hasSecret = false, readOnly = false }: Props = $props();

	let testing = $state(false);
	let tested = $state<SSOTestResult | null>(null);
	let testError = $state('');

	async function test() {
		testing = true;
		testError = '';
		tested = null;

		try {
			tested = await ssoApi.test(form.toTest());
		} catch (err) {
			testError = messageOf(err);
		} finally {
			testing = false;
		}
	}
</script>

{#snippet testButton()}
	<Button
		icon="ri-flask-line"
		variant="outline"
		onclick={test}
		loading={testing}
		disabled={testing}
	>
		Test connection
	</Button>
{/snippet}

{#snippet testResult()}
	{#if testError}
		<Alert>{testError}</Alert>
	{:else if tested?.authorization_endpoint}
		<Alert tone="success">
			{`Discovery worked: people are sent to ${tested.authorization_endpoint} to sign in.`}
		</Alert>
		{#if tested.unsupported_scopes?.length}
			<Alert tone="warning">
				{`The provider does not list ${tested.unsupported_scopes.join(' ')} among its scopes, and some providers — Keycloak among them — refuse the whole sign-in over a scope they do not know. Remove it, or add it at the provider first.`}
			</Alert>
		{/if}
	{:else if tested?.identity_provider}
		<Alert tone="success">
			{`The metadata is ${tested.identity_provider.entity_id}'s: people are sent to ${tested.identity_provider.sso_url} to sign in.`}
		</Alert>
	{/if}
{/snippet}

{#if form.protocol === 'oidc'}
	<FormSection
		title="OpenID Connect"
		description="What the provider gave you when you registered this server there."
		action={readOnly ? undefined : testButton}
	>
		<TextField
			label="Issuer"
			bind:value={form.issuer}
			hint="Its discovery document is read from the issuer's /.well-known/openid-configuration."
			placeholder="https://acme.okta.com"
			required
			readonly={readOnly}
		/>
		<FieldGrid>
			<TextField label="Client ID" bind:value={form.clientId} required readonly={readOnly} />
			<Select
				label="Authenticate with"
				bind:value={form.clientAuth}
				options={[
					{ value: 'client_secret', label: 'Client secret' },
					{ value: 'private_key_jwt', label: 'Signed assertion (private_key_jwt)' }
				]}
				hint={form.clientAuth === 'private_key_jwt'
					? 'This server signs with a key of its own; give the provider its JWKS URL, shown above once this is saved.'
					: undefined}
				disabled={readOnly}
			/>
		</FieldGrid>
		{#if form.clientAuth === 'client_secret'}
			<PasswordField
				label="Client secret"
				bind:value={form.clientSecret}
				autocomplete="new-password"
				hint={hasSecret ? 'A secret is stored. Type a new one to replace it.' : undefined}
				disabled={readOnly}
			/>
		{/if}
		<TextField
			label="Scopes"
			bind:value={form.scopes}
			hint="Space separated. openid is always asked for; email and profile unless you name others."
			placeholder="email profile groups"
			readonly={readOnly}
		/>
		<SwitchField
			label="Trust addresses sent without email_verified"
			description="Off, an address counts only when the provider says it is verified. Some, such as Microsoft Entra ID, never say so. Turn it on only for a provider that controls every address it sends. One it says is not verified is always refused."
			bind:checked={form.assumeEmailVerified}
			disabled={readOnly}
		/>
		{@render testResult()}
	</FormSection>
{:else}
	<FormSection
		title="SAML 2.0"
		description="The provider’s own metadata: from an address, or the file it gave you."
		action={readOnly ? undefined : testButton}
	>
		<TextField
			label="Metadata URL"
			bind:value={form.metadataUrl}
			hint="Read when you save, and again every day."
			placeholder="https://login.microsoftonline.com/…/federationmetadata.xml"
			readonly={readOnly}
		/>
		{#if !form.metadataUrl.trim()}
			<Textarea
				label="Metadata XML"
				bind:value={form.metadata}
				rows={5}
				hint="Or paste the file the provider gave you."
			/>
		{/if}
		<Select
			label="Name ID format"
			bind:value={form.nameIdFormat}
			options={nameIdFormats}
			readonly={readOnly}
		/>
		<SwitchField
			label="Sign authentication requests"
			description="For providers that require it. The certificate is in this server's metadata."
			bind:checked={form.signRequests}
			disabled={readOnly}
		/>
		{@render testResult()}
	</FormSection>
{/if}
