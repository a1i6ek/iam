<script lang="ts">
	import type { PhoneSettings } from '#lib/api/index.js';
	import { Alert, Badge, FieldGrid, FormSection, SwitchField, TextField } from '#lib/ui/index.js';
	import { formatDateTime } from '#lib/utils/format.js';

	type Props = {
		stored: PhoneSettings;
		/** The Meta app's secret as typed; the stored one is never read back. */
		secret: string;
		forget: boolean;
	};

	let { stored, secret = $bindable(), forget = $bindable() }: Props = $props();

	const callbackReachable = $derived.by(() => {
		const callback = URL.parse(stored.whatsapp_callback_url);
		return (
			callback !== null &&
			callback.protocol === 'https:' &&
			!['localhost', '127.0.0.1', '[::1]'].includes(callback.hostname)
		);
	});
</script>

<FormSection
	title="WhatsApp webhook"
	description="Where Meta reports on every code sent: delivered, read, or failed, and why. Most failures — a number not on WhatsApp, a template paused — are told only here. In your app's dashboard, under WhatsApp → Configuration, give Meta the callback URL and verify token below, then subscribe to the messages field."
	icon="ri-webhook-line"
>
	{#snippet meta()}
		{#if stored.whatsapp_reported_at}
			<Badge size="sm" tone="success" dot>Reporting</Badge>
		{:else}
			<Badge size="sm" tone="neutral" dot>No report yet</Badge>
		{/if}
	{/snippet}

	<FieldGrid spacing="comfortable">
		<TextField
			label="Callback URL"
			value={stored.whatsapp_callback_url}
			readonly
			copyable
			hint="The sign-in pages' address, with /webhooks/whatsapp."
		/>

		<TextField
			label="Verify token"
			value={stored.whatsapp_verify_token}
			readonly
			copyable
			hint="Meta sends it back once, to prove the address is yours."
		/>
	</FieldGrid>

	{#if !callbackReachable}
		<Alert tone="warning">
			Meta posts only to a public https address. Set IAM_ISSUER to where the sign-in pages are
			served on the internet, such as https://id.example.com.
		</Alert>
	{/if}

	<TextField
		label="App secret"
		icon="ri-lock-line"
		bind:value={secret}
		type="password"
		autocomplete="off"
		maxlength={1024}
		disabled={forget}
		placeholder={stored.has_whatsapp_app_secret ? 'Stored — type to replace it' : ''}
		hint="In your app's dashboard under App settings → Basic. Meta signs every report with it, and one not signed is refused. Sealed, and never read back."
	/>

	{#if stored.has_whatsapp_app_secret}
		<SwitchField
			label="Forget the stored app secret"
			description="Removed when you save. No report is taken without it."
			bind:checked={forget}
			onchange={() => (secret = '')}
		/>
	{/if}

	{#if stored.whatsapp_reported_at}
		<p class="report">
			Last report {formatDateTime(stored.whatsapp_reported_at)}.
			{#if stored.whatsapp_failure && stored.whatsapp_failed_at}
				Last failure {formatDateTime(stored.whatsapp_failed_at)}:
				<code>{stored.whatsapp_failure}</code>
			{/if}
		</p>
	{/if}
</FormSection>

<style>
	.report {
		margin: 0;
		color: var(--color-text-hint);
		font: var(--font-body);
	}
</style>
