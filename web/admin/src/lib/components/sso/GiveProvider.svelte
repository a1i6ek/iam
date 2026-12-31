<script lang="ts">
	import type { SSOConnection, SSOProtocol } from '#lib/api/index.js';
	import { Button, FormSection, TextField } from '#lib/ui/index.js';
	import { saveFile } from '#lib/utils/download.js';
	import { providerAddresses } from './addresses';

	type Props = {
		/** null for a connection being made: its addresses are shown before it is. */
		connection: SSOConnection | null;
		issuer: string;
		protocol: SSOProtocol;
		identifier: string;
	};

	let { connection, issuer, protocol, identifier }: Props = $props();

	const addresses = $derived(providerAddresses(issuer, identifier));
	const given = $derived(connection?.service_provider);
	const named = $derived(identifier !== '');
</script>

{#snippet address(label: string, value: string, hint?: string)}
	<TextField
		{label}
		value={named ? value : ''}
		placeholder="Name the connection first"
		{hint}
		readonly
		copyable={named}
	/>
{/snippet}

<FormSection
	title="Give the provider"
	description={protocol === 'oidc'
		? 'Register this server at the provider as a web application, with this redirect URI.'
		: 'Give the provider the metadata address or, if it asks for them one by one, these.'}
>
	{#if protocol === 'oidc'}
		{@render address(
			'Redirect URI',
			given?.callback_url ?? addresses.callback,
			'The provider sends people back here after they sign in.'
		)}
		{#if given?.jwks_url}
			{@render address(
				'JWKS URL',
				given.jwks_url,
				'Where the provider finds the key this server signs with.'
			)}
		{/if}
	{:else}
		{@render address('ACS URL (reply URL)', given?.acs_url ?? addresses.acs)}
		{@render address('Entity ID (audience)', given?.entity_id ?? addresses.entityId)}
		{#if connection}
			{@render address('Metadata URL of this server', given?.metadata_url ?? addresses.metadata)}
			<div>
				<Button
					icon="ri-download-2-line"
					variant="outline"
					onclick={() =>
						saveFile(
							`${connection.slug}-certificate.pem`,
							given?.certificate ?? '',
							'application/x-pem-file'
						)}
				>
					Download signing certificate
				</Button>
			</div>
		{/if}
	{/if}
</FormSection>
