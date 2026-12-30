<script lang="ts">
	import { createMutation } from '@tanstack/svelte-query';
	import { adminsApi, type AdminSecurity } from '#lib/api/index.js';
	import { notify } from '#lib/components/common/index.js';
	import { Alert, Badge, ConfirmDialog, Panel, Select, SwitchField } from '#lib/ui/index.js';

	type Props = {
		security: AdminSecurity;
		selfHasMFA: boolean;
	};

	let { security, selfHasMFA }: Props = $props();

	const idleChoices = [15, 30, 60, 120, 240, 480, 720].map((minutes) => ({
		value: String(minutes),
		label:
			minutes < 60 ? `${minutes} minutes` : `${minutes / 60} ${minutes === 60 ? 'hour' : 'hours'}`
	}));

	// svelte-ignore state_referenced_locally
	let current = $state(security);

	let saving = $state(false);
	let confirming = $state(false);

	const without = $derived(Math.max(current.administrators - current.with_mfa, 0));

	const save = createMutation(() => ({
		mutationFn: (required: boolean) => adminsApi.updateSecurity({ require_mfa: required }),
		onSuccess: (result) => {
			notify.success(
				result.require_mfa
					? 'Administrators now need a second factor'
					: 'Administrators no longer need a second factor'
			);
			current = result;
			confirming = false;
		},
		onError: (err: unknown) => {
			confirming = false;
			notify.error(err, 'Could not change this setting');
		},
		onSettled: () => {
			saving = false;
		}
	}));

	const saveIdle = createMutation(() => ({
		mutationFn: (minutes: number) => adminsApi.updateSecurity({ idle_timeout_minutes: minutes }),
		onSuccess: (result) => {
			notify.success('Idle timeout changed');
			current = result;
		},
		onError: (err: unknown) => notify.error(err, 'Could not change the idle timeout')
	}));

	function set(required: boolean) {
		if (required && !confirming) {
			confirming = true;
			return;
		}

		saving = true;
		save.mutate(required);
	}
</script>

<Panel title="Two-factor sign-in" icon="ri-shield-keyhole-line">
	{#snippet meta()}
		<Badge size="sm" tone={without === 0 ? 'info' : 'danger'}>
			{current.with_mfa} of {current.administrators}
			{current.administrators === 1 ? 'administrator has one' : 'administrators have one'}
		</Badge>
	{/snippet}

	<div class="settings">
		<SwitchField
			label="Require an authenticator"
			description="Every administrator sets one up before they can do anything else, and none of them can turn it off again."
			checked={current.require_mfa}
			disabled={saving}
			onchange={(on) => set(on)}
		/>

		<Select
			label="Sign out an idle session after"
			value={String(current.idle_timeout_minutes)}
			options={idleChoices.some((choice) => choice.value === String(current.idle_timeout_minutes))
				? idleChoices
				: [
						{
							value: String(current.idle_timeout_minutes),
							label: `${current.idle_timeout_minutes} minutes`
						},
						...idleChoices
					]}
			hint="An administrator who has not used the panel for this long signs in again. Every session ends after twelve hours whatever this says."
			disabled={saveIdle.isPending}
			onchange={(value) => saveIdle.mutate(Number(value))}
		/>
	</div>
</Panel>

<ConfirmDialog
	bind:open={confirming}
	title="Require two-factor sign-in?"
	description={without > 0
		? `${without} ${without === 1 ? 'administrator has' : 'administrators have'} no authenticator yet. They will be able to do nothing but set one up — including you, if that is you.`
		: 'Every administrator already has one, so nothing changes for them today. New ones will be asked to set one up before anything else.'}
	tone="danger"
	icon="ri-shield-keyhole-line"
	confirmLabel="Require it"
	busy={saving}
	onconfirm={() => set(true)}
>
	{#if !selfHasMFA}
		<Alert tone="danger">
			<strong>You have none yet:</strong> the next page you load will ask you to set one up, and you will
			not be able to turn this off again until you have.
		</Alert>
	{/if}
</ConfirmDialog>

<style>
	/* The page is a table's width: side by side, neither setting is drawn across it. */
	.settings {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(min(22rem, 100%), 1fr));
		align-items: start;
		gap: var(--space-4) var(--space-6);
	}

	.settings > :global(.switch-field) {
		padding-top: 0;
	}
</style>
