<script lang="ts">
	import { refreshAll } from '$app/navigation';
	import { account, type User } from '#lib/api/index.js';
	import { messageOf, useTranslator } from '#lib/i18n/index.js';
	import { notify } from '#lib/state/toast.svelte.js';
	import { formatDate } from '#lib/utils/format.js';
	import { Alert, Button, Panel } from '../ui/index.js';
	import ModalPage from '../ui/ModalPage.svelte';
	import PresenceCheck from './PresenceCheck.svelte';

	type Props = {
		user: User;
		/** The organisation's, in which the date is shown. */
		timezone: string;
	};

	let { user, timezone }: Props = $props();

	const t = useTranslator();

	let confirming = $state(false);
	let busy = $state(false);

	async function remove(password: string) {
		busy = true;

		try {
			await account.deleteAccount(user.has_password ? password : '');
			confirming = false;
			notify.success(t('deletion.requested'));
			await refreshAll();
		} catch (err) {
			notify.error(messageOf(err, t));
		} finally {
			busy = false;
		}
	}

	async function keep() {
		busy = true;

		try {
			await account.keepAccount();
			notify.success(t('deletion.kept'));
			await refreshAll();
		} catch (err) {
			notify.error(messageOf(err, t));
		} finally {
			busy = false;
		}
	}
</script>

<Panel id="delete-account" title={t('deletion.title')} description={t('deletion.intro')}>
	{#if user.delete_after}
		<Alert tone="warning">
			{t('deletion.scheduled', { date: formatDate(user.delete_after, t, timezone) })}
		</Alert>
	{/if}

	{#snippet footer()}
		{#if user.delete_after}
			<Button loading={busy} onclick={keep}>{t('deletion.keep')}</Button>
		{:else}
			<Button variant="outline" colorPalette="danger" onclick={() => (confirming = true)}>
				{t('deletion.delete')}
			</Button>
		{/if}
	{/snippet}
</Panel>

<ModalPage
	bind:open={confirming}
	title={t('deletion.confirm_title')}
	closeLabel={t('action.cancel')}
>
	<p class="confirm">{t('deletion.confirm_body')}</p>
	<PresenceCheck
		asksPassword={user.has_password}
		confirm={t('deletion.delete')}
		danger
		{busy}
		onconfirm={remove}
		oncancel={() => (confirming = false)}
	/>
</ModalPage>

<style>
	.confirm {
		margin: 0 0 var(--space-4);
		color: var(--color-text-hint);
		font: var(--font-body);
	}
</style>
