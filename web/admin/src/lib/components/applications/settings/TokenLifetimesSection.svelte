<script lang="ts">
	import { LifetimeField } from '#lib/components/common/index.js';
	import { FormSection, Select, TextField } from '#lib/ui/index.js';
	import type { ApplicationForm } from '../form.svelte';

	type Props = { form: ApplicationForm };

	let { form }: Props = $props();

	const algorithms = [
		{
			value: 'ES256',
			label: 'ES256',
			description: 'P-256: the quickest, with the smallest tokens'
		},
		{
			value: 'RS256',
			label: 'RS256',
			description: 'For a library that expects it, such as Spring Security’s sign-in'
		},
		{ value: 'PS256', label: 'PS256', description: 'RSA with PSS padding' }
	];
</script>

<FormSection
	title="Token lifetimes"
	description="For developers: how long the tokens the application is given are valid. Short is safer; a signed-in app renews them on its own."
>
	<div class="pair">
		<LifetimeField
			label="Access token"
			bind:minutes={form.accessMinutes}
			maxMinutes={form.maxAccessMinutes}
		/>
		{#if !form.machine}
			<TextField
				label="ID token"
				bind:value={form.idMinutes}
				type="number"
				min="1"
				suffix="minutes"
			/>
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
</style>
