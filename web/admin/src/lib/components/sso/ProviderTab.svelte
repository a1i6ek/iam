<script lang="ts">
	import type { SSOConnection } from '#lib/api/index.js';
	import { FieldGrid, FormSection, TextField } from '#lib/ui/index.js';
	import type { SSOForm } from './form.svelte';
	import GiveProvider from './GiveProvider.svelte';
	import IdentityProvider from './IdentityProvider.svelte';
	import ProviderFields from './ProviderFields.svelte';

	type Props = { form: SSOForm; connection: SSOConnection; issuer: string; readOnly: boolean };

	let { form, connection, issuer, readOnly }: Props = $props();
</script>

<FormSection title="Connection" description="How the sign-in page and this panel name it.">
	<FieldGrid>
		<TextField
			label="Name"
			bind:value={form.name}
			hint={`Shown as “Continue with ${form.name.trim() || '…'}”.`}
			required
			readonly={readOnly}
		/>
		<TextField
			label="Identifier"
			value={connection.slug}
			hint="In the addresses the provider was given, so it cannot change."
			readonly
		/>
	</FieldGrid>
</FormSection>

<GiveProvider {connection} {issuer} protocol={connection.protocol} identifier={connection.slug} />
<ProviderFields {form} hasSecret={connection.has_client_secret} {readOnly} />
<IdentityProvider {connection} {readOnly} />
