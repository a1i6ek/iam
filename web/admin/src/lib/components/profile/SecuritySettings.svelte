<script lang="ts">
	import { startRegistration } from '@simplewebauthn/browser';
	import { createQuery, useQueryClient } from '@tanstack/svelte-query';
	import { adminApi, messageOf, mfaApi, type AdminSession } from '#lib/api/index.js';
	import RecoveryCodes from '#lib/components/mfa/RecoveryCodes.svelte';
	import TotpSetup from '#lib/components/mfa/TotpSetup.svelte';
	import SessionList from '#lib/components/profile/SessionList.svelte';
	import { notify } from '#lib/components/common/index.js';
	import {
		Alert,
		Badge,
		Button,
		ConfirmDialog,
		List,
		ListItem,
		Panel,
		TextField,
		Thumb
	} from '#lib/ui/index.js';
	import { keys, mfaStatusOptions, profileSessionsOptions } from '#lib/query/index.js';
	import { formatRelative } from '#lib/utils/format.js';

	const queryClient = useQueryClient();

	const status = createQuery(() => mfaStatusOptions());
	const ownSessions = createQuery(() => profileSessionsOptions());

	const mfa = $derived(status.data ?? null);
	const sessions = $derived(ownSessions.data ?? []);
	const loading = $derived(status.isPending || ownSessions.isPending);
	const activeSessions = $derived(sessions.filter((session) => session.active).length);

	const codesLeft = $derived(mfa?.recovery_codes_left ?? 0);

	type Mode = 'reading' | 'enrolling' | 'replacing' | 'codes';

	let mode = $state<Mode>('reading');

	let asking = $state<'disable' | 'codes' | 'passkey' | 'remove' | null>(null);
	let code = $state('');
	let passkeyLabel = $state('');
	let removing = $state<string | null>(null);

	const askingLabel = $derived(
		{
			disable: 'Code from your authenticator, to turn it off',
			codes: 'Code from your authenticator, for new codes',
			passkey: 'Code from your authenticator, to add a passkey',
			remove: 'Code from your authenticator, to remove the passkey'
		}[asking ?? 'codes']
	);
	let busy = $state(false);
	let newCodes = $state<string[]>([]);

	const error = $derived(
		status.error || ownSessions.error
			? messageOf(status.error ?? ownSessions.error, 'Could not read your account')
			: ''
	);

	let ending = $state<string | null>(null);
	let confirmingOthers = $state(false);
	let endingOthers = $state(false);

	const otherSessions = $derived(sessions.filter((session) => session.active && !session.current));

	async function endSession(session: AdminSession) {
		ending = session.id;

		try {
			await adminApi.endSession(session.id);
			notify.success('Session signed out');
			await queryClient.invalidateQueries({ queryKey: keys.profile.sessions });
		} catch (err) {
			notify.error(err, 'Could not sign that session out');
		} finally {
			ending = null;
		}
	}

	async function endOthers() {
		endingOthers = true;

		try {
			const { ended } = await adminApi.endOtherSessions();
			notify.success(
				ended === 1 ? 'One other session signed out' : `${ended} other sessions signed out`
			);
			confirmingOthers = false;
			await queryClient.invalidateQueries({ queryKey: keys.profile.sessions });
		} catch (err) {
			confirmingOthers = false;
			notify.error(err, 'Could not sign the other sessions out');
		} finally {
			endingOthers = false;
		}
	}

	function backToReading() {
		mode = 'reading';
		asking = null;
		code = '';
		newCodes = [];
		void queryClient.invalidateQueries({ queryKey: keys.profile.all });
	}

	async function disable() {
		busy = true;

		try {
			await mfaApi.disable(code.trim());
			notify.success('Two-factor sign-in turned off');
			backToReading();
		} catch (err) {
			notify.error(err, 'Could not turn two-factor sign-in off');
		} finally {
			busy = false;
		}
	}

	async function addPasskey() {
		busy = true;

		try {
			const { passkey } = await mfaApi.beginPasskey(code.trim());
			const made = await startRegistration({ optionsJSON: passkey });
			await mfaApi.finishPasskey(passkeyLabel.trim(), made);
			notify.success('Passkey added', 'You can sign in with it instead of a code.');
			passkeyLabel = '';
			backToReading();
		} catch (err) {
			if (!(err instanceof Error && err.name === 'NotAllowedError')) {
				notify.error(err, 'Could not add the passkey');
			}
		} finally {
			busy = false;
		}
	}

	async function removePasskey() {
		if (!removing) return;
		busy = true;

		try {
			await mfaApi.removePasskey(removing, code.trim());
			notify.success('Passkey removed');
			removing = null;
			backToReading();
		} catch (err) {
			notify.error(err, 'Could not remove the passkey');
		} finally {
			busy = false;
		}
	}

	const confirmAsked = () =>
		({ disable, codes: regenerate, passkey: addPasskey, remove: removePasskey })[
			asking ?? 'codes'
		]();

	async function regenerate() {
		busy = true;

		try {
			const { recovery_codes } = await mfaApi.recoveryCodes(code.trim());
			notify.success('New recovery codes made', 'Save them now: the old ones no longer work.');
			newCodes = recovery_codes;
			mode = 'codes';
			asking = null;
			code = '';
		} catch (err) {
			notify.error(err, 'Could not make new recovery codes');
		} finally {
			busy = false;
		}
	}
</script>

<div class="sections">
	{#if mode === 'enrolling' || mode === 'replacing'}
		<Panel
			title={mode === 'replacing' ? 'Replace your authenticator' : 'Set up an authenticator'}
			icon="ri-shield-keyhole-line"
		>
			<TotpSetup
				replacing={mode === 'replacing'}
				onDone={backToReading}
				onCancel={() => (mode = 'reading')}
			/>
		</Panel>
	{:else if mode === 'codes'}
		<Panel title="New recovery codes" icon="ri-shield-keyhole-line">
			<RecoveryCodes codes={newCodes} onDone={backToReading} />
		</Panel>
	{:else}
		{#if error}<Alert>{error}</Alert>{/if}

		<Panel title="Two-factor sign-in" icon="ri-shield-keyhole-line" flush>
			{#snippet meta()}
				{#if loading}
					<Badge size="sm">Loading</Badge>
				{:else if mfa?.enabled}
					<Badge size="sm" tone="success" dot>On</Badge>
				{:else if mfa?.required}
					<Badge size="sm" tone="danger" dot>Required</Badge>
				{:else if mfa}
					<Badge size="sm" dot>Off</Badge>
				{:else}
					<Badge size="sm">Unknown</Badge>
				{/if}
			{/snippet}

			{#if !mfa}
				<p class="quiet padded">{loading ? 'Reading your account…' : 'Not available.'}</p>
			{:else if !mfa.enabled}
				<div class="prose">
					<p>
						An authenticator app asks for a six-digit code when you sign in, so a password on its
						own is not enough to get in as you.
					</p>
					<Button onclick={() => (mode = 'enrolling')}>Set one up</Button>
				</div>
			{:else}
				<List look="flush" label="Two-factor">
					<ListItem
						title="Authenticator"
						description={mfa.confirmed_at ? `Set up ${formatRelative(mfa.confirmed_at)}` : 'Set up'}
					>
						{#snippet lead()}<Thumb icon="ri-shield-keyhole-line" />{/snippet}
						{#snippet end()}
							<Button variant="outline" onclick={() => (mode = 'replacing')}>Replace</Button>
						{/snippet}
					</ListItem>

					{#each mfa.passkeys as passkey (passkey.id)}
						<ListItem
							title={passkey.label}
							description={passkey.last_used_at
								? `Passkey, last used ${formatRelative(passkey.last_used_at)}`
								: `Passkey, added ${formatRelative(passkey.added_at)}`}
						>
							{#snippet lead()}<Thumb icon="ri-fingerprint-line" />{/snippet}
							{#snippet end()}
								<Button
									variant="outline"
									onclick={() => {
										removing = passkey.id;
										asking = 'remove';
									}}
								>
									Remove
								</Button>
							{/snippet}
						</ListItem>
					{/each}

					<ListItem
						title="Passkeys"
						description="Sign in with your device's fingerprint, face or PIN instead of a code."
					>
						{#snippet lead()}<Thumb icon="ri-fingerprint-line" />{/snippet}
						{#snippet end()}
							<Button variant="outline" onclick={() => (asking = 'passkey')}>Add</Button>
						{/snippet}
					</ListItem>

					<ListItem
						title="Recovery codes"
						description="Each one signs you in once if you lose your phone."
					>
						{#snippet end()}
							<Badge size="sm" tone={codesLeft > 2 ? 'neutral' : 'warning'}>
								{codesLeft} left
							</Badge>
							<Button variant="outline" onclick={() => (asking = 'codes')}>New</Button>
						{/snippet}
					</ListItem>

					{#if !mfa.required}
						<ListItem title="Turn it off" description="A password alone will sign you in again.">
							{#snippet end()}
								<Button
									variant="outline"
									colorPalette="danger"
									onclick={() => (asking = 'disable')}
								>
									Turn off
								</Button>
							{/snippet}
						</ListItem>
					{/if}
				</List>

				{#if asking}
					<div class="asking">
						{#if asking === 'passkey'}
							<TextField
								label="Name"
								bind:value={passkeyLabel}
								placeholder="Work laptop"
								maxlength={100}
								disabled={busy}
							/>
						{/if}
						<TextField
							label={askingLabel}
							bind:value={code}
							inputmode="numeric"
							autocomplete="one-time-code"
							maxlength={16}
							disabled={busy}
						/>

						<div class="buttons">
							<Button
								variant="outline"
								disabled={busy}
								onclick={() => {
									asking = null;
									removing = null;
									code = '';
								}}
							>
								Cancel
							</Button>
							<Button
								colorPalette={asking === 'disable' || asking === 'remove' ? 'danger' : 'neutral'}
								loading={busy}
								disabled={busy || code.trim() === ''}
								onclick={confirmAsked}
							>
								{{
									disable: 'Turn off',
									codes: 'Make new codes',
									passkey: 'Add a passkey',
									remove: 'Remove passkey'
								}[asking]}
							</Button>
						</div>
					</div>
				{/if}
			{/if}
		</Panel>

		<Panel title="Sessions" icon="ri-computer-line" flush>
			{#snippet meta()}
				{#if loading}
					<Badge size="sm">Loading</Badge>
				{:else}
					<Badge size="sm" tone={activeSessions > 0 ? 'success' : 'neutral'} dot>
						{activeSessions} active
					</Badge>
				{/if}
			{/snippet}

			{#if loading && sessions.length === 0}
				<p class="quiet padded">Reading your sessions…</p>
			{:else}
				<SessionList {sessions} onEnd={endSession} {ending} />

				{#if otherSessions.length > 0}
					<div class="asking">
						<div class="buttons">
							<Button
								variant="outline"
								colorPalette="danger"
								onclick={() => (confirmingOthers = true)}
							>
								Sign out other sessions
							</Button>
						</div>
					</div>
				{/if}
			{/if}
		</Panel>
	{/if}
</div>

<ConfirmDialog
	bind:open={confirmingOthers}
	title={`Sign out of ${otherSessions.length} other ${otherSessions.length === 1 ? 'session' : 'sessions'}?`}
	description="Every other browser signed in as you is signed out at once. This one stays signed in."
	tone="warning"
	confirmLabel="Sign out everywhere else"
	busy={endingOthers}
	onconfirm={endOthers}
/>

<style>
	.sections {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
	}

	.quiet {
		font: var(--font-body-sm);
		margin: 0;
		color: var(--color-text-hint);
	}

	.padded {
		padding: var(--space-4);
	}

	.prose {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: var(--space-3);
		padding: var(--space-4);
	}

	.prose p {
		font: var(--font-body-sm);
		margin: 0;
		color: var(--color-text-hint);
	}

	.asking {
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
		padding: var(--space-4);
		border-top: var(--vk-border-width) solid var(--color-border);
		background: var(--color-well);
	}

	.buttons {
		display: flex;
		justify-content: flex-end;
		gap: var(--space-2);
	}
</style>
