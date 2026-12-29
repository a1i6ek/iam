<script lang="ts">
	import { createMutation } from '@tanstack/svelte-query';
	import {
		phoneApi,
		type Language,
		type PhoneChannel,
		type PhoneSettingsInput
	} from '#lib/api/index.js';
	import { notify, PhoneField } from '#lib/components/common/index.js';
	import { Button, FormSection, Select } from '#lib/ui/index.js';

	type Props = {
		languages: Language[];
		defaultCountry: string;
		/** The form as it stands, saved or not. */
		settings: PhoneSettingsInput;
		/** Which channels have what they need to send. */
		ready: Record<PhoneChannel, boolean>;
	};

	let { languages, defaultCountry, settings, ready }: Props = $props();

	let testTo = $state('');
	let testToReady = $state(false);
	let testChannel = $state<PhoneChannel>('telegram');
	// svelte-ignore state_referenced_locally
	let testLanguage = $state(
		(languages.find((language) => language.is_default) ?? languages[0])?.code ?? ''
	);
	const languageOptions = $derived(
		languages.map((language) => ({ value: language.code, label: language.name }))
	);

	const channelOptions = [
		{ value: 'telegram' as const, label: 'Telegram' },
		{ value: 'whatsapp' as const, label: 'WhatsApp' }
	];

	const testReady = $derived(testToReady && ready[testChannel]);

	const test = createMutation(() => ({
		mutationFn: () =>
			phoneApi.test({
				...settings,
				channel: testChannel,
				language: testLanguage,
				phone: testTo.trim()
			}),
		onSuccess: (result) => {
			notify.success(
				`Test code sent to ${result.to}`,
				result.channel === 'telegram'
					? 'It arrives in Telegram, from the Verification Codes account.'
					: 'It arrives in WhatsApp, from your business number.'
			);
		},
		onError: (err: unknown) => notify.error(err, 'Could not send a test code')
	}));

	function sendTest() {
		if (test.isPending || !testReady) return;
		test.mutate();
	}
</script>

<FormSection
	title="Send a test"
	description="One code with the settings on this form, saved or not, so a channel can be tried before anybody's sign-in depends on it. A token left blank is the stored one."
	icon="ri-chat-check-line"
>
	<div class="try">
		<Select label="Channel" bind:value={testChannel} options={channelOptions} />

		{#if testChannel === 'whatsapp' && languageOptions.length > 1}
			<Select label="Page language" bind:value={testLanguage} options={languageOptions} />
		{/if}

		<PhoneField
			label="Send a test code to"
			bind:value={testTo}
			bind:ready={testToReady}
			{defaultCountry}
		/>

		<Button
			size="lg"
			variant="outline"
			onclick={sendTest}
			loading={test.isPending}
			disabled={test.isPending || !testReady}
		>
			Send
		</Button>
	</div>
</FormSection>

<style>
	.try {
		display: flex;
		align-items: flex-end;
		gap: var(--space-2);
	}

	.try > :global(:has(.phone)) {
		flex: 1;
		min-width: 0;
	}

	@media (max-width: 34rem) {
		.try {
			flex-direction: column;
			align-items: stretch;
			gap: var(--space-3);
		}
	}
</style>
