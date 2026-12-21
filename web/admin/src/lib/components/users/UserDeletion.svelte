<script lang="ts">
	import { useQueryClient } from '@tanstack/svelte-query';
	import { usersApi, type UserDeletion, type UserRecord } from '#lib/api/index.js';
	import {
		Button,
		ConfirmDialog,
		FormSection,
		List,
		ListItem,
		Thumb,
		Time,
		notify
	} from '#lib/components/ui/index.js';
	import { keys } from '#lib/query/index.js';
	import { identifierOf, typedConfirmation } from '#lib/utils/format.js';

	type Props = {
		user: UserRecord;
		editable: boolean;
		/** Called once marked or restored, so the dialog shows where it stands. */
		onchanged: (deletion: UserDeletion) => void;
		/** Called once deleted for good: the dialog has nothing left to show. */
		ondeleted: () => void;
	};

	let { user, editable, onchanged, ondeleted }: Props = $props();

	const queryClient = useQueryClient();

	let confirmingMark = $state(false);
	let confirmingNow = $state(false);
	let busy = $state(false);

	const name = $derived(identifierOf(user));
	const marked = $derived(user.delete_after !== null);

	function refresh() {
		return Promise.all([
			queryClient.invalidateQueries({ queryKey: keys.users.all }),
			queryClient.invalidateQueries({ queryKey: keys.sessions.all })
		]);
	}

	async function run(action: () => Promise<void>, failure: string) {
		busy = true;
		try {
			await action();
			confirmingMark = confirmingNow = false;
			await refresh();
		} catch (err) {
			notify.error(err, failure);
		} finally {
			busy = false;
		}
	}

	const mark = () =>
		run(async () => {
			onchanged(await usersApi.markDeleted(user.id));
			notify.success('User marked deleted', 'They are deleted for good in 7 days.');
		}, 'Could not mark this user deleted');

	const restore = () =>
		run(async () => {
			onchanged(await usersApi.restore(user.id));
			notify.success(
				'User restored',
				user.is_blocked ? 'They stay blocked until you unblock them.' : undefined
			);
		}, 'Could not restore this user');

	const deleteNow = () =>
		run(async () => {
			await usersApi.remove(user.id);
			notify.success('User deleted');
			ondeleted();
		}, 'Could not delete this user');
</script>

<FormSection
	title="Deletion"
	description="Takes effect at once, without saving. A user marked deleted is kept for 7 days, then deleted for good."
>
	<List bordered label="Deletion">
		<ListItem
			title={marked ? 'Marked deleted' : 'Not marked'}
			description={marked
				? undefined
				: 'Marking blocks the account, signs them out everywhere and deletes it in 7 days, unless restored.'}
		>
			{#snippet lead()}
				<Thumb icon={marked ? 'ri-delete-bin-line' : 'ri-user-line'} />
			{/snippet}

			{#if marked && user.delete_after}
				<span class="when">
					Deleted for good on <Time value={user.delete_after} />.
					{user.is_blocked
						? 'Blocked until then.'
						: 'They asked for it, and can still keep it from their profile page.'}
				</span>
			{/if}

			{#snippet end()}
				{#if editable}
					<span class="actions">
						{#if marked}
							<Button variant="subtle" onclick={restore} loading={busy && !confirmingNow}>
								Restore
							</Button>
						{:else}
							<Button
								variant="subtle"
								colorPalette="danger"
								onclick={() => (confirmingMark = true)}
							>
								Mark deleted
							</Button>
						{/if}
						<Button variant="subtle" colorPalette="danger" onclick={() => (confirmingNow = true)}>
							Delete now
						</Button>
					</span>
				{/if}
			{/snippet}
		</ListItem>
	</List>
</FormSection>

<ConfirmDialog
	bind:open={confirmingMark}
	title="Mark this user deleted?"
	description={`${name} will be blocked and signed out everywhere at once, and deleted for good in 7 days. Until then you can restore them here.`}
	icon="ri-delete-bin-line"
	tone="danger"
	confirmLabel="Mark deleted"
	{busy}
	onConfirm={mark}
/>

<ConfirmDialog
	bind:open={confirmingNow}
	title="Delete this user now?"
	description={`${name} is deleted for good at once, with the sessions they have open and the roles they hold. This cannot be undone.`}
	confirmText={typedConfirmation([name], 'user')}
	icon="ri-delete-bin-2-line"
	tone="danger"
	confirmLabel="Delete now"
	{busy}
	onConfirm={deleteNow}
/>

<style>
	.when {
		color: var(--color-text-hint);
	}

	.actions {
		display: inline-flex;
		gap: var(--space-2);
	}
</style>
