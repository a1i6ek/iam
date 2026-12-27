<script lang="ts">
	import { refreshAll } from '$app/navigation';
	import { account, type TwoStep } from '#lib/api/index.js';
	import { messageOf, useTranslator } from '#lib/i18n/index.js';
	import { Badge, Button, List, ListItem, notify, Panel } from '#lib/ui/index.js';
	import AuthenticatorSetup from './AuthenticatorSetup.svelte';
	import FactorRow from './FactorRow.svelte';
	import PasskeyAdd from './PasskeyAdd.svelte';
	import PresenceCheck from './PresenceCheck.svelte';
	import RecoveryCodeSheet from './RecoveryCodeSheet.svelte';

	type Props = { twoStep: TwoStep; timezone: string };

	let { twoStep, timezone }: Props = $props();

	const t = useTranslator();

	let open = $state<'authenticator' | 'passkey' | 'codes' | null>(null);
	let confirmed = $state(false);
	let password = $state('');

	function start(what: 'authenticator' | 'passkey') {
		open = what;
		password = '';
		confirmed = !twoStep.asks_password;
	}

	function close() {
		open = null;
		confirmed = false;
		password = '';
	}
	let shown = $state<string[]>([]);
	let replacing = $state(false);

	async function added(codes: string[]) {
		close();
		shown = codes;
		await refreshAll();
	}

	async function replaceCodes(password: string) {
		replacing = true;

		try {
			const { recovery_codes } = await account.newRecoveryCodes(password);
			shown = recovery_codes ?? [];
			open = null;
			await refreshAll();
		} catch (err) {
			notify.error(messageOf(err, t));
		} finally {
			replacing = false;
		}
	}
</script>

{#snippet confirm()}
	<PresenceCheck
		asksPassword
		confirm={t('security.continue')}
		onconfirm={(typed) => ((password = typed), (confirmed = true))}
		oncancel={close}
	/>
{/snippet}

{#snippet authenticatorSetup()}
	{#if confirmed}
		<AuthenticatorSetup
			begin={() => account.beginAuthenticator(password)}
			confirm={account.confirmAuthenticator}
			onadded={({ recovery_codes }) => added(recovery_codes ?? [])}
			oncancel={close}
		/>
	{:else}
		{@render confirm()}
	{/if}
{/snippet}

{#snippet passkeyAdd()}
	{#if confirmed}
		<PasskeyAdd
			begin={() => account.beginPasskey(password)}
			finish={account.finishPasskey}
			onadded={({ recovery_codes }) => added(recovery_codes ?? [])}
			oncancel={close}
		/>
	{:else}
		{@render confirm()}
	{/if}
{/snippet}

{#snippet codesCheck()}
	<PresenceCheck
		asksPassword={twoStep.asks_password}
		confirm={t('security.recovery_new')}
		busy={replacing}
		onconfirm={replaceCodes}
		oncancel={() => (open = null)}
	/>
{/snippet}

<Panel
	id="two-step"
	title={t('security.two_step_title')}
	description={t('security.two_step_description')}
>
	{#snippet meta()}
		<Badge
			size="md"
			tone={twoStep.enabled ? 'success' : 'neutral'}
			icon={twoStep.enabled ? 'ri-shield-check-line' : undefined}
		>
			{twoStep.enabled ? t('security.two_step_on') : t('security.two_step_off')}
		</Badge>
	{/snippet}

	{#if shown.length > 0}
		<RecoveryCodeSheet codes={shown} ondone={() => (shown = [])} />
	{/if}

	<List>
		{#if twoStep.authenticator}
			<FactorRow
				factor={twoStep.authenticator}
				icon="ri-smartphone-line"
				name={t('security.authenticator_title')}
				asksPassword={twoStep.asks_password}
				{timezone}
			/>
		{:else if twoStep.offered}
			<ListItem
				icon="ri-smartphone-line"
				description={t('security.authenticator_description')}
				below={open === 'authenticator' ? authenticatorSetup : undefined}
			>
				{#snippet title()}{t('security.authenticator_title')}{/snippet}
				{#snippet end()}
					{#if open !== 'authenticator'}
						<Button variant="outline" size="sm" onclick={() => start('authenticator')}>
							{t('security.authenticator_set_up')}
						</Button>
					{/if}
				{/snippet}
			</ListItem>
		{/if}

		{#each twoStep.passkeys as passkey (passkey.id)}
			<FactorRow
				factor={passkey}
				icon="ri-fingerprint-line"
				name={passkey.label || t('security.passkey_unnamed')}
				asksPassword={twoStep.asks_password}
				{timezone}
			/>
		{/each}

		{#if twoStep.offered}
			<ListItem
				icon="ri-fingerprint-line"
				description={t('security.passkeys_description')}
				below={open === 'passkey' ? passkeyAdd : undefined}
			>
				{#snippet title()}{t('security.passkeys_title')}{/snippet}
				{#snippet end()}
					{#if open !== 'passkey'}
						<Button variant="outline" size="sm" onclick={() => start('passkey')}>
							{t('security.passkey_add')}
						</Button>
					{/if}
				{/snippet}
			</ListItem>
		{/if}

		{#if twoStep.enabled}
			<ListItem
				icon="ri-key-line"
				description={t('security.recovery_left', { count: twoStep.recovery_codes_left })}
				below={open === 'codes' ? codesCheck : undefined}
			>
				{#snippet title()}{t('security.recovery_title')}{/snippet}
				{#snippet end()}
					{#if open !== 'codes'}
						<Button variant="outline" size="sm" onclick={() => (open = 'codes')}>
							{t('security.recovery_new')}
						</Button>
					{/if}
				{/snippet}
			</ListItem>
		{/if}
	</List>
</Panel>
