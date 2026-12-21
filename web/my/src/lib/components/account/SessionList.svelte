<script lang="ts">
	import { refreshAll } from '$app/navigation';
	import { account, type Session } from '#lib/api/index.js';
	import { messageOf, useTranslator } from '#lib/i18n/index.js';
	import { notify } from '#lib/state/toast.svelte.js';
	import { describeDevice, timeAgo } from '#lib/utils/format.js';
	import { Badge, Button, ItemList, ItemRow, Note, Panel } from '../ui/index.js';
	import ModalPage from '../ui/ModalPage.svelte';

	type Props = {
		sessions: Session[];
		timezone: string;
	};

	// The time zone stays a prop for the pages that pass it; times here are relative.
	let { sessions }: Props = $props();

	const t = useTranslator();

	let ending = $state<string | null>(null);
	let confirmingOthers = $state(false);
	let endingOthers = $state(false);

	const others = $derived(sessions.filter((session) => !session.current).length);

	async function end(id: string) {
		ending = id;

		try {
			await account.endSession(id);
			notify.success(t('security.session_ended'));
			await refreshAll();
		} catch (err) {
			notify.error(messageOf(err, t));
		} finally {
			ending = null;
		}
	}

	async function endOthers() {
		endingOthers = true;

		try {
			await account.endOtherSessions();
			notify.success(t('security.others_ended'));
			confirmingOthers = false;
			await refreshAll();
		} catch (err) {
			notify.error(messageOf(err, t));
		} finally {
			endingOthers = false;
		}
	}
</script>

<Panel
	id="sessions"
	title={t('security.sessions_title')}
	description={t('security.sessions_description')}
>
	{#snippet meta()}
		<Badge size="md">{sessions.length}</Badge>
	{/snippet}

	<ItemList>
		{#each sessions as session (session.id)}
			<ItemRow
				icon="ri-computer-line"
				detail={[
					t('security.session_line', {
						ip: session.ip || t('security.unknown_address'),
						when: timeAgo(session.last_used_at, t),
						signed_in: timeAgo(session.signed_in_at, t)
					}),
					session.provider && t('security.session_via', { provider: session.provider.name })
				]
					.filter(Boolean)
					.join(' · ')}
			>
				{#snippet title()}
					{describeDevice(session.user_agent, t)}
					{#if session.current}
						<Badge size="sm" tone="success">{t('security.this_device')}</Badge>
					{/if}
				{/snippet}
				{#snippet actions()}
					{#if !session.current}
						<Button
							variant="outline"
							colorPalette="danger"
							size="sm"
							loading={ending === session.id}
							onclick={() => end(session.id)}
						>
							{t('action.sign_out')}
						</Button>
					{/if}
				{/snippet}
			</ItemRow>
		{/each}
	</ItemList>

	{#if others === 0}
		<Note size="sm">{t('security.no_other_sessions')}</Note>
	{:else}
		<div class="others">
			<Button variant="outline" colorPalette="danger" onclick={() => (confirmingOthers = true)}>
				{t('security.end_others')}
			</Button>
		</div>
	{/if}
</Panel>

<ModalPage
	bind:open={confirmingOthers}
	title={t('security.end_others')}
	closeLabel={t('action.cancel')}
>
	<p class="confirm">{t('security.end_others_body')}</p>
	<div class="actions">
		<Button block colorPalette="danger" loading={endingOthers} onclick={endOthers}>
			{t('action.sign_out')}
		</Button>
		<Button block variant="soft" disabled={endingOthers} onclick={() => (confirmingOthers = false)}>
			{t('action.cancel')}
		</Button>
	</div>
</ModalPage>

<style>
	.others {
		display: flex;
		justify-content: flex-start;
	}

	.confirm {
		margin: 0 0 var(--space-4);
		color: var(--color-text-hint);
		font: var(--font-body);
	}

	.actions {
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
	}
</style>
