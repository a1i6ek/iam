<script lang="ts">
	import { enhance } from '$app/forms';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { untrack } from 'svelte';
	import { createMutation, useQueryClient } from '@tanstack/svelte-query';
	import { applicationsApi, type Application, type ApplicationWithSecret } from '#lib/api/index.js';
	import { submit } from '#lib/forms.js';
	import {
		Button,
		ConfirmDialog,
		DangerZone,
		Disclosure,
		notify
	} from '#lib/components/ui/index.js';
	import { keys } from '#lib/query/index.js';
	import { typedConfirmation } from '#lib/utils/format.js';
	import { BUILT_IN } from './applications';
	import { ApplicationForm } from './form.svelte';
	import GeneralSection from './settings/GeneralSection.svelte';
	import GrantsSection from './settings/GrantsSection.svelte';
	import MobileAppSection from './settings/MobileAppSection.svelte';
	import NativeSignInSection from './settings/NativeSignInSection.svelte';
	import RedirectsSection from './settings/RedirectsSection.svelte';
	import RolesSection from './settings/RolesSection.svelte';
	import SignInSection from './settings/SignInSection.svelte';
	import StayingSignedInSection from './settings/StayingSignedInSection.svelte';
	import TokenLifetimesSection from './settings/TokenLifetimesSection.svelte';

	type Props = { application: Application; editable: boolean };

	let { application, editable }: Props = $props();

	const queryClient = useQueryClient();
	const form = new ApplicationForm();

	let saving = $state(false);
	/** Developers' settings, folded away until wanted. */
	let advanced = $state(false);
	const machine = $derived(application.profile === 'machine');
	const native = $derived(application.profile === 'native' || application.profile === 'desktop');

	let confirmingDelete = $state(false);
	let deleting = $state(false);

	// Filled once per application: a refetch in the background leaves what is being typed alone.
	const id = $derived(application.id);
	$effect(() => {
		void id;
		untrack(() => form.fill(application));
	});

	const save = submit<ApplicationWithSecret>({
		input: () => [application.id, form.toInput()],
		when: () => editable && form.ready && !saving,
		pending: (busy) => (saving = busy),
		done: async (result) => {
			queryClient.setQueryData(keys.applications.one(application.id), result.application);
			form.fill(result.application);
			notify.success('Settings saved');
			await queryClient.invalidateQueries({ queryKey: keys.applications.all });
		},
		failed: (err) => notify.error(err, 'Could not save these settings')
	});

	const remove = createMutation(() => ({
		mutationFn: () => applicationsApi.remove(application.id),
		onSuccess: async () => {
			notify.success(`${application.name} deleted`);
			await goto(resolve('/(panel)/applications'));
			await Promise.all([
				queryClient.invalidateQueries({ queryKey: keys.applications.all }),
				queryClient.invalidateQueries({ queryKey: keys.roles.all })
			]);
		},
		onError: (err: unknown) => {
			notify.error(err, 'Could not delete this application');
			deleting = false;
			confirmingDelete = false;
		}
	}));
</script>

<form method="POST" action="/actions/applications?/update" use:enhance={save}>
	<!-- The fieldset is made again per application: Chrome does not lay a fieldset's container-query
	     sections out again when siblings between them are removed. -->
	{#key application.id}
		<!-- What most people change, then what developers do, folded away: one page, one save. -->
		<fieldset disabled={!editable}>
			<GeneralSection {form} />
			{#if !machine}
				<RedirectsSection {form} />
				<SignInSection {form} />
				<StayingSignedInSection {form} />
			{/if}

			<Disclosure
				title="Advanced"
				description={machine
					? 'How long its tokens last.'
					: native
						? 'Grants and scopes, token lifetimes, roles in tokens, native sign-in and app builds.'
						: 'Grants and scopes, token lifetimes and roles in tokens.'}
				bind:open={advanced}
			>
				{#if !machine}
					<GrantsSection {form} />
				{/if}
				<TokenLifetimesSection {form} />
				{#if !machine}
					<RolesSection {form} current={application} />
				{/if}
				{#if native}
					<NativeSignInSection {form} />
				{/if}
				{#if form.input.profile === 'native'}
					<MobileAppSection {form} />
				{/if}
			</Disclosure>
		</fieldset>
	{/key}

	{#if editable}
		<div class="actions">
			<Button variant="subtle" onclick={() => form.fill(application)} disabled={saving}>
				Discard
			</Button>
			<Button type="submit" loading={saving} disabled={saving || !form.ready}>Save changes</Button>
		</div>

		{#if !BUILT_IN.has(application.client_id)}
			<DangerZone
				title="Delete this application"
				description="Its roles, and everyone's hold on them, go too. Tokens it already has keep working until they expire. This cannot be undone."
				label="Delete"
				onclick={() => (confirmingDelete = true)}
			/>
		{/if}
	{/if}
</form>

<ConfirmDialog
	bind:open={confirmingDelete}
	title={`Delete ${application.name}?`}
	description="Its roles, and everyone's hold on them, go too. This cannot be undone."
	confirmText={typedConfirmation([application.name], 'application')}
	confirmLabel="Delete"
	busy={deleting}
	onConfirm={() => {
		if (deleting) return;
		deleting = true;
		remove.mutate();
	}}
/>

<style>
	form {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
	}

	fieldset {
		min-width: 0;
		margin: 0;
		padding: 0;
		border: none;
	}

	.actions {
		display: flex;
		justify-content: flex-end;
		gap: var(--space-2);
	}
</style>
