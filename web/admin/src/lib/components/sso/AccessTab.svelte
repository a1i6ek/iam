<script lang="ts">
	import type { Application } from '#lib/api/index.js';
	import { BUILT_IN } from '#lib/components/applications/applications.js';
	import {
		FormSection,
		MultiSelect,
		Note,
		Radio,
		Select,
		SwitchField,
		Textarea,
		TextField
	} from '#lib/ui/index.js';
	import type { SSOForm } from './form.svelte';
	import { lifetimeOptions } from './state';

	type Props = {
		form: SSOForm;
		applications: Application[];
		canReadApplications: boolean;
		/** Whether a domain is proved: single sign-on is required of nobody before. */
		proved: boolean;
		readOnly: boolean;
	};

	let { form, applications, canReadApplications, proved, readOnly }: Props = $props();

	const secondFactors = [
		{ value: 'local', label: 'This server' },
		{ value: 'provider', label: 'The provider' }
	] as const;

	// One chosen that this list does not hold, deleted or not this
	// administrator's to see, stays shown, so a save never drops it unseen.
	const choices = $derived([
		...applications
			.filter((one) => one.profile !== 'machine' && !BUILT_IN.has(one.client_id))
			.map((one) => ({ value: one.id, label: one.name })),
		...form.applications
			.filter((id) => !applications.some((one) => one.id === id))
			.map((id) => ({ value: id, label: 'Another application', description: id }))
	]);

	const uid = $props.id();
	const reach = $derived(form.limitApplications ? 'chosen' : 'all');
	const choose = (value: string) => (form.limitApplications = value === 'chosen');
</script>

<FormSection title="Sign-in" description="How people at the organisation’s domains come in.">
	<SwitchField
		label="Require single sign-on"
		description={proved || form.enforceDomains
			? 'People at the proved domains sign in only through the provider: passwords, codes, passkeys and social accounts are refused.'
			: 'Prove a domain first. Then people there can be made to sign in only through the provider.'}
		bind:checked={form.enforceDomains}
		disabled={readOnly || (!proved && !form.enforceDomains)}
	/>
	<SwitchField
		label="Show a button on the sign-in page"
		description={`“Continue with ${form.name.trim() || '…'}”. Off, people reach it by typing their work address.`}
		bind:checked={form.showOnLogin}
		disabled={readOnly}
	/>
</FormSection>

<FormSection
	title="Applications"
	description="Where a sign-in through this connection leads. Its people always reach their own account page."
>
	<fieldset disabled={readOnly}>
		<legend class="sr-only">Applications it signs people in to</legend>
		<Radio
			name="reach-{uid}"
			value="all"
			label="Every application"
			group={reach}
			onchange={choose}
		/>
		<Radio
			name="reach-{uid}"
			value="chosen"
			label="Only the ones chosen"
			description="Best for a partner: a new application stays out of its reach until it is added here."
			group={reach}
			onchange={choose}
		/>
	</fieldset>
	{#if form.limitApplications}
		<MultiSelect
			label="Applications"
			bind:value={form.applications}
			options={choices}
			placeholder="Choose applications"
			readonly={readOnly}
		/>
		{#if !canReadApplications}
			<Note
				>Your roles do not let you list the applications, so only the ones chosen are shown.</Note
			>
		{/if}
		{#if !form.enforceDomains}
			<Note>
				This holds sign-ins through the provider alone. Require single sign-on too, or its people
				can reach other applications by signing in another way.
			</Note>
		{/if}
	{/if}
</FormSection>

<FormSection
	title="Session"
	description="How soon someone who left the organisation loses access here."
>
	<Select
		label="Sign in again after"
		bind:value={
			() => String(form.sessionLifetimeHours),
			(value) => (form.sessionLifetimeHours = Number(value))
		}
		options={lifetimeOptions(form.sessionLifetimeHours)}
		hint="Counted from the sign-in, however much it is used. The provider is asked again after it."
		readonly={readOnly}
	/>
</FormSection>

<FormSection
	title="Second factor"
	description="Asked only by a login flow that requires two-step verification."
>
	<Select
		label="Second factor"
		bind:value={form.secondFactor}
		options={secondFactors}
		hint={form.secondFactor === 'local'
			? 'People are asked for their account’s own second factor here, after the provider.'
			: 'The provider’s own second factor counts when its answer shows one.'}
		readonly={readOnly}
	/>
	{#if form.secondFactor === 'provider'}
		{#if form.protocol === 'oidc'}
			<TextField
				label="Accepted amr values"
				bind:value={form.acceptedAmr}
				hint="Space separated. The id_token’s amr has to hold one of them; mfa is the standard one."
				placeholder="mfa"
				readonly={readOnly}
			/>
		{:else}
			<Textarea
				label="Authentication contexts"
				bind:value={form.mfaContexts}
				rows={3}
				hint="One per line: the AuthnContextClassRef values that mean the provider asked for a second factor. SAML names no standard one."
			/>
		{/if}
		<Note>
			When the provider’s answer shows none of them, the account’s own second factor is asked for
			instead, and the activity log says so.
		</Note>
	{/if}
</FormSection>

<style>
	fieldset {
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
		min-width: 0;
		margin: 0;
		padding: 0;
		border: 0;
	}
</style>
