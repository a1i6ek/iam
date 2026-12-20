<script lang="ts">
	import { FormSection, Note, Select } from '#lib/components/ui/index.js';
	import type { ApplicationForm } from '../form.svelte';
	import { unusedChoices } from '../form.svelte';

	type Props = { form: ApplicationForm };

	let { form }: Props = $props();

	const unused = $derived(unusedChoices(form.refreshIdleDays));
	/** Staying signed in is refresh tokens: without the grant, there are none. */
	const refreshes = $derived(form.input.grant_types.includes('refresh_token'));
</script>

{#if !form.machine}
	<FormSection
		title="Staying signed in"
		description="People stay signed in to the app until they sign out, as in Telegram. Signing out, ending the session in their account, or being blocked ends it at once."
	>
		{#if refreshes}
			<Select
				label="Sign out if the app is not used for"
				bind:value={form.refreshIdleDays}
				options={unused}
				hint="Someone who comes back after longer signs in again. Each use starts the count again."
			/>
		{:else}
			<Note boxed>
				People sign in again each time: turn on Refresh token under Advanced → Grants and scopes to
				keep them signed in.
			</Note>
		{/if}
	</FormSection>
{/if}
