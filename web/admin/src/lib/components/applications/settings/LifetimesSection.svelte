<script lang="ts">
	import { FormSection, Input, Note, Select, SwitchField } from '#lib/components/ui/index.js';
	import type { ApplicationForm } from '../form.svelte';
	import { unusedChoices } from '../form.svelte';

	type Props = { form: ApplicationForm };

	let { form }: Props = $props();

	const algorithms = [
		{ value: 'RS256', label: 'RS256', description: 'What every OpenID Connect client accepts' },
		{ value: 'PS256', label: 'PS256', description: 'RSA with PSS padding' },
		{ value: 'ES256', label: 'ES256', description: 'P-256: smaller tokens' }
	];

	const unused = $derived(unusedChoices(form.refreshIdleDays));
	/** Staying signed in is refresh tokens: without the grant, there are none. */
	const refreshes = $derived(form.input.grant_types.includes('refresh_token'));
</script>

{#if !form.machine}
	<FormSection
		title="Staying signed in to the app"
		description="How long people stay signed in to this application once it has their tokens. How long the sign-in page remembers them is the login flow’s (Sessions)."
	>
		{#if !refreshes}
			<Note boxed>
				People sign in again each time: turn on Refresh token in the Sign-in tab to keep them signed
				in.
			</Note>
		{/if}
		<SwitchField
			label="Stay signed in until signing out"
			disabled={!refreshes}
			description="As Telegram and VK do: someone who keeps using the app stays signed in. Signing out, ending the session in their account, or being blocked ends it."
			bind:checked={form.input.keep_signed_in}
			onChange={(on) => form.keepSignedIn(on)}
		/>

		{#if form.input.keep_signed_in}
			<Select
				label="Sign out if the app is not used for"
				bind:value={form.refreshIdleDays}
				options={unused}
				hint="Someone who comes back after longer signs in again. Each use starts the count again."
			/>
		{:else}
			<div class="pair">
				<Input
					label="Sign in again after"
					bind:value={form.refreshDays}
					type="number"
					min="1"
					max="365"
					suffix="days"
					hint="However often the app is used."
				/>
				<Input
					label="Or when not used for"
					bind:value={form.refreshIdleDays}
					type="number"
					min="1"
					max={form.refreshDays}
					suffix="days"
					hint="Whichever comes first."
				/>
			</div>
		{/if}

		<Note boxed>
			{#if form.input.keep_signed_in}
				The app is given a refresh token at every sign-in. When its access token runs out, it trades
				the refresh token for new tokens and keeps the new refresh token; it never asks the person
				to sign in again.
			{:else}
				The app is given a refresh token only when it asks for the <code>offline_access</code>
				scope, which this application must allow (Sign-in tab).
			{/if}
		</Note>
	</FormSection>
{/if}

<FormSection
	title="Token lifetimes"
	description="For developers: how long the tokens the application is given are valid. Short is safer; a signed-in app renews them on its own."
>
	<div class="pair">
		<Input
			label="Access token"
			bind:value={form.accessMinutes}
			type="number"
			min="1"
			max={form.machine ? 15 : 60}
			suffix="minutes"
		/>
		{#if !form.machine}
			<Input label="ID token" bind:value={form.idMinutes} type="number" min="1" suffix="minutes" />
		{/if}
	</div>
	{#if !form.machine}
		<Select
			label="ID tokens signed with"
			bind:value={form.input.id_token_signed_response_alg}
			options={algorithms}
			hint="Its logout tokens are signed the same way."
		/>
	{/if}
</FormSection>

<style>
	.pair {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(12rem, 1fr));
		gap: var(--space-3);
	}

	code {
		font-family: var(--font-family-mono);
	}
</style>
