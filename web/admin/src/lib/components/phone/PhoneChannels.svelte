<script lang="ts">
	import { enhance } from '$app/forms';
	import { useQueryClient } from '@tanstack/svelte-query';
	import { type Language, type PhoneResponse, type PhoneSettings } from '#lib/api/index.js';
	import { notify } from '#lib/components/common/index.js';
	import {
		Badge,
		FieldGrid,
		FormSection,
		SaveBar,
		Select,
		SwitchField,
		Textarea,
		TextField
	} from '#lib/ui/index.js';
	import { keys } from '#lib/query/index.js';
	import { submit } from '#lib/forms.js';
	import { countryList } from '#lib/utils/phone.js';
	import CountryChecklist from './CountryChecklist.svelte';
	import TestCode from './TestCode.svelte';
	import WhatsAppWebhook from './WhatsAppWebhook.svelte';

	type Props = {
		settings: PhoneResponse;
		languages: Language[];
	};

	let { settings, languages }: Props = $props();

	const queryClient = useQueryClient();

	const stored = $derived(settings.phone);

	function formOf(phone: PhoneSettings) {
		return {
			telegram_enabled: phone.telegram_enabled,
			whatsapp_enabled: phone.whatsapp_enabled,
			whatsapp_phone_number_id: phone.whatsapp_phone_number_id,
			whatsapp_template: phone.whatsapp_template,
			whatsapp_language: phone.whatsapp_language,
			template_languages: { ...phone.whatsapp_template_languages },
			limited: phone.countries.length > 0,
			countries: [...phone.countries],
			default_country: phone.default_country,
			test_numbers: phone.test_numbers.join('\n')
		};
	}

	// Seeded once, when the panel is first drawn: a refetch in the background
	// leaves what is being typed alone, and a save fills it in again.
	// svelte-ignore state_referenced_locally
	let form = $state(formOf(settings.phone));

	/** Tokens are never read back: typing one replaces the stored one, leaving the field alone keeps it. */
	let telegramToken = $state('');
	let whatsAppToken = $state('');
	let forgetTelegram = $state(false);
	let forgetWhatsApp = $state(false);
	/** The Meta app's secret, kept like the tokens: it checks the webhook's signature. */
	let appSecret = $state('');
	let forgetAppSecret = $state(false);

	let saving = $state(false);

	function discard() {
		telegramToken = '';
		whatsAppToken = '';
		forgetTelegram = false;
		forgetWhatsApp = false;
		appSecret = '';
		forgetAppSecret = false;
		form = formOf(stored);
	}

	const input = $derived({
		telegram_enabled: form.telegram_enabled,
		whatsapp_enabled: form.whatsapp_enabled,
		whatsapp_phone_number_id: form.whatsapp_phone_number_id.trim(),
		whatsapp_template: form.whatsapp_template.trim(),
		whatsapp_language: form.whatsapp_language.trim()
	});

	const templateLanguages = $derived(
		Object.fromEntries(
			Object.entries(form.template_languages)
				.map(([page, language]) => [page, language.trim()])
				.filter(([, language]) => language !== '')
		)
	);
	const sameLanguages = (a: Record<string, string>, b: Record<string, string>) =>
		Object.keys(a).length === Object.keys(b).length &&
		Object.entries(a).every(([page, language]) => b[page] === language);

	const countries = $derived(form.limited ? form.countries : []);
	const defaultCountry = $derived(
		countries.length === 0 || countries.includes(form.default_country) ? form.default_country : ''
	);
	const countriesChanged = $derived(
		countries.join() !== stored.countries.join() || defaultCountry !== stored.default_country
	);

	const testNumbers = $derived(
		form.test_numbers
			.split('\n')
			.map((line) => line.trim())
			.filter((line) => line !== '')
	);
	const testNumbersChanged = $derived(testNumbers.join() !== stored.test_numbers.join());

	const allCountries = countryList();
	const defaultOptions = $derived(
		(countries.length > 0
			? allCountries.filter((country) => countries.includes(country.code))
			: allCountries
		).map((country) => ({
			value: country.code,
			label: `${country.flag}  ${country.name} (${country.dial})`
		}))
	);

	function tokenInput(typed: string, forget: boolean, has: boolean): string | undefined {
		if (typed.trim() !== '') return typed.trim();
		return forget && has ? '' : undefined;
	}

	const tokens = $derived({
		telegram_token: tokenInput(telegramToken, forgetTelegram, stored.has_telegram_token),
		whatsapp_token: tokenInput(whatsAppToken, forgetWhatsApp, stored.has_whatsapp_token)
	});

	const appSecretInput = $derived(
		tokenInput(appSecret, forgetAppSecret, stored.has_whatsapp_app_secret)
	);

	/** Whether a channel will have its token once saved. */
	const hasTelegram = $derived(
		tokens.telegram_token !== undefined ? tokens.telegram_token !== '' : stored.has_telegram_token
	);
	const hasWhatsApp = $derived(
		tokens.whatsapp_token !== undefined ? tokens.whatsapp_token !== '' : stored.has_whatsapp_token
	);
	const whatsAppComplete = $derived(
		hasWhatsApp && input.whatsapp_phone_number_id !== '' && input.whatsapp_template !== ''
	);

	const dirty = $derived(
		countriesChanged ||
			testNumbersChanged ||
			!sameLanguages(templateLanguages, stored.whatsapp_template_languages) ||
			appSecretInput !== undefined ||
			tokens.telegram_token !== undefined ||
			tokens.whatsapp_token !== undefined ||
			(Object.keys(input) as (keyof typeof input)[]).some((key) => input[key] !== stored[key])
	);

	const complete = $derived(
		(!form.limited || countries.length > 0) &&
			input.whatsapp_language !== '' &&
			(!input.telegram_enabled || hasTelegram) &&
			(!input.whatsapp_enabled || whatsAppComplete)
	);

	const save = submit<PhoneResponse>({
		input: () => [
			{
				...input,
				...tokens,
				whatsapp_app_secret: appSecretInput,
				whatsapp_template_languages: templateLanguages,
				countries,
				default_country: defaultCountry,
				test_numbers: testNumbers
			}
		],
		when: () => dirty && complete,
		pending: (busy) => (saving = busy),
		done: (result) => {
			queryClient.setQueryData(keys.phone.settings, result);
			form = formOf(result.phone);
			telegramToken = '';
			whatsAppToken = '';
			forgetTelegram = false;
			forgetWhatsApp = false;
			appSecret = '';
			forgetAppSecret = false;
			notify.success(
				'Settings saved',
				result.phone.channels.length > 0
					? 'The next code goes out with these settings.'
					: 'No channel is on: nobody can sign in with a phone number.'
			);
		},
		failed: (err) => notify.error(err, 'Could not save these settings')
	});
</script>

<form method="POST" action="/actions/phone?/update" use:enhance={save}>
	<FormSection
		title="Telegram"
		description="Codes sent through Telegram Gateway, as a message from Telegram's own Verification Codes account. Only numbers with a Telegram account receive them."
		icon="ri-telegram-line"
	>
		{#snippet meta()}
			{#if stored.channels.includes('telegram')}
				<Badge size="sm" tone="success" dot>Sending</Badge>
			{:else}
				<Badge size="sm" tone="neutral" dot>Off</Badge>
			{/if}
		{/snippet}

		<SwitchField
			label="Send codes by Telegram"
			description="Offered to people signing in with a phone number."
			bind:checked={form.telegram_enabled}
		/>

		<TextField
			label="API token"
			icon="ri-lock-line"
			bind:value={telegramToken}
			type="password"
			autocomplete="off"
			maxlength={1024}
			disabled={forgetTelegram}
			placeholder={stored.has_telegram_token ? 'Stored — type to replace it' : ''}
			hint="From gateway.telegram.org, under API. Sealed with the server's secret key, and never read back."
		/>

		{#if stored.has_telegram_token}
			<SwitchField
				label="Forget the stored token"
				description="Removed when you save. Telegram must be off first."
				bind:checked={forgetTelegram}
				onchange={() => (telegramToken = '')}
			/>
		{/if}
	</FormSection>

	<FormSection
		title="WhatsApp"
		description="Codes sent through the WhatsApp Cloud API, from your business number, with an approved authentication template. Before Meta sends to anyone but your test recipients: register the business number, add a payment method to the WhatsApp Business account, and publish the app."
		icon="ri-whatsapp-line"
	>
		{#snippet meta()}
			{#if stored.channels.includes('whatsapp')}
				<Badge size="sm" tone="success" dot>Sending</Badge>
			{:else}
				<Badge size="sm" tone="neutral" dot>Off</Badge>
			{/if}
		{/snippet}

		<SwitchField
			label="Send codes by WhatsApp"
			description="Offered to people signing in with a phone number."
			bind:checked={form.whatsapp_enabled}
		/>

		<FieldGrid spacing="comfortable">
			<TextField
				label="Phone number ID"
				bind:value={form.whatsapp_phone_number_id}
				maxlength={64}
				inputmode="numeric"
				hint="The sending number's ID in WhatsApp Manager — not the number itself."
			/>

			<TextField
				label="Access token"
				icon="ri-lock-line"
				bind:value={whatsAppToken}
				type="password"
				autocomplete="off"
				maxlength={1024}
				disabled={forgetWhatsApp}
				placeholder={stored.has_whatsapp_token ? 'Stored — type to replace it' : ''}
				hint="A system user's permanent token. Sealed, and never read back."
			/>

			<TextField
				label="Template name"
				bind:value={form.whatsapp_template}
				maxlength={512}
				placeholder="sign_in_code"
				hint="An approved Authentication template with a copy-code button."
			/>

			<TextField
				label="Template language"
				bind:value={form.whatsapp_language}
				maxlength={16}
				placeholder="en"
				hint="The language the template was approved in, such as en or en_US. Pages in a language not set below get this one."
			/>
		</FieldGrid>

		{#if languages.length > 0}
			<div class="by-language">
				<p>
					A code goes in the language of the sign-in page it was asked on. Give each page language
					the language its translation of the template was approved in, such as ru, or leave it
					empty for the one above.
				</p>
				<FieldGrid spacing="comfortable">
					{#each languages as language (language.code)}
						<TextField
							label="{language.name} pages ({language.code})"
							bind:value={
								() => form.template_languages[language.code] ?? '',
								(typed) => (form.template_languages[language.code] = typed)
							}
							maxlength={16}
							placeholder={form.whatsapp_language || 'en'}
						/>
					{/each}
				</FieldGrid>
				<p>
					Telegram writes its own message, in the language of the reader's Telegram app: there is
					nothing to set for it.
				</p>
			</div>
		{/if}

		{#if stored.has_whatsapp_token}
			<SwitchField
				label="Forget the stored token"
				description="Removed when you save. WhatsApp must be off first."
				bind:checked={forgetWhatsApp}
				onchange={() => (whatsAppToken = '')}
			/>
		{/if}
	</FormSection>

	<WhatsAppWebhook {stored} bind:secret={appSecret} bind:forget={forgetAppSecret} />

	<FormSection
		title="Countries"
		description="Whose numbers may sign in, and the country the number field starts on. A number from a country not ticked is refused before any code is sent."
		icon="ri-earth-line"
	>
		{#snippet meta()}
			{#if stored.countries.length > 0}
				<Badge size="sm" tone="neutral">{stored.countries.length} ticked</Badge>
			{:else}
				<Badge size="sm" tone="neutral">Every country</Badge>
			{/if}
		{/snippet}

		<SwitchField
			label="Only some countries"
			description="Off, a number from anywhere may sign in."
			bind:checked={form.limited}
		/>

		{#if form.limited}
			<CountryChecklist bind:value={form.countries} />
			{#if countries.length === 0}
				<p class="warning">Tick at least one country, or turn this off.</p>
			{/if}
		{/if}

		<Select
			label="Start the number field on"
			bind:value={form.default_country}
			options={defaultOptions}
			placeholder="By the page’s language"
			clearable
			hint="Anyone can pick another country there. By the page’s language: Kyrgyz and Russian pages start on Kyrgyzstan and Russia."
		/>
	</FormSection>

	<FormSection
		title="Test numbers"
		description="Developers' numbers that sign in with a fixed code instead of a sent one, so testing an app costs no messages. Only the numbers listed: everyone else gets a real code."
		icon="ri-code-s-slash-line"
	>
		{#snippet meta()}
			{#if stored.test_numbers.length > 0}
				<Badge size="sm" tone="warning">{stored.test_numbers.length} listed</Badge>
			{/if}
		{/snippet}

		<Textarea
			label="Numbers"
			bind:value={form.test_numbers}
			rows={3}
			placeholder="+996700000001"
			hint="One per line, with the country code, at most 20. Their code is zeros, one per digit (000000 for six), and nothing is sent. Anybody who knows a listed number can sign in to its account: list only test accounts, and remove them when testing is over."
		/>
	</FormSection>

	<TestCode
		{languages}
		defaultCountry={stored.default_country}
		settings={{ ...input, ...tokens, whatsapp_template_languages: templateLanguages }}
		ready={{ telegram: hasTelegram, whatsapp: whatsAppComplete }}
	/>

	{#if dirty}
		<SaveBar {saving} ready={complete} ondiscard={discard} />
	{/if}
</form>

<style>
	form > :global(.save-bar) {
		margin-top: var(--space-5);
	}

	.warning {
		color: var(--color-danger);
		font: var(--font-body);
	}

	.by-language {
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
	}

	.by-language p {
		margin: 0;
		color: var(--color-text-hint);
		font: var(--font-body);
	}
</style>
