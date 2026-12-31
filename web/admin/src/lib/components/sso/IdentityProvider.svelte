<script lang="ts">
	import { createMutation, useQueryClient } from '@tanstack/svelte-query';
	import { ssoApi, type SSOConnection } from '#lib/api/index.js';
	import { notify, Time } from '#lib/components/common/index.js';
	import { Alert, Button, FormSection, Note } from '#lib/ui/index.js';
	import { keys } from '#lib/query/index.js';
	import { certificateExpiring } from './certificate';

	type Props = { connection: SSOConnection; readOnly?: boolean };

	let { connection, readOnly = false }: Props = $props();

	const queryClient = useQueryClient();
	const expiring = $derived(certificateExpiring(connection));

	const refresh = createMutation(() => ({
		mutationFn: () => ssoApi.refreshMetadata(connection.id),
		onSuccess: async ({ connection: saved }) => {
			notify.success('Metadata read again');
			queryClient.setQueryData(keys.sso.one(saved.id), saved);
			await queryClient.invalidateQueries({ queryKey: keys.sso.list });
		},
		onError: (err: unknown) => notify.error(err, 'Could not read the metadata again')
	}));
</script>

{#if connection.identity_provider}
	<FormSection title="The identity provider" description="What its metadata says about it.">
		<dl class="facts">
			<dt>Entity ID</dt>
			<dd><code>{connection.identity_provider.entity_id}</code></dd>
			<dt>Sign-in URL</dt>
			<dd><code>{connection.identity_provider.sso_url}</code></dd>
			{#if connection.identity_provider.certificate_expires}
				<dt>Certificate expires</dt>
				<dd>
					<Time value={connection.identity_provider.certificate_expires} />
				</dd>
			{/if}
		</dl>

		{#if expiring}
			<Alert tone="warning">
				Its certificate expires soon. Refresh the metadata once the provider has a new one.
			</Alert>
		{/if}

		{#if connection.metadata_url}
			{#if connection.metadata_error}
				<Alert>
					{`The last read of its metadata failed: ${connection.metadata_error}. The copy read before is kept, and it is tried again within the hour.`}
				</Alert>
			{:else if connection.metadata_checked_at}
				<Note>
					Its metadata is read again from its address every day; last
					<Time value={connection.metadata_checked_at} relative />.
				</Note>
			{/if}
		{/if}

		{#if !readOnly && connection.metadata_url}
			<div>
				<Button
					icon="ri-refresh-line"
					variant="outline"
					onclick={() => refresh.mutate()}
					loading={refresh.isPending}
				>
					Refresh metadata
				</Button>
			</div>
		{/if}
	</FormSection>
{/if}

<style>
	.facts {
		font: var(--font-body);
		display: grid;
		grid-template-columns: max-content 1fr;
		gap: var(--space-1) var(--space-3);
		margin: 0;
	}

	.facts dt {
		color: var(--color-text-hint);
	}

	.facts dd {
		margin: 0;
		overflow-wrap: anywhere;
	}

	.facts code {
		font-family: var(--font-family-mono);
	}
</style>
