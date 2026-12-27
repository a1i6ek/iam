<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { UserSessionRecord } from '#lib/api/index.js';
	import { Time } from '#lib/components/common/index.js';
	import { Button, CellText, type Column, DataTable } from '#lib/ui/index.js';
	import { markFor } from '#lib/components/social/providers.js';
	import { describeUserAgent } from '#lib/utils/format.js';

	type Props = {
		emptyHint?: string;
		emptyAction?: Snippet;
		sessions: UserSessionRecord[];
		empty: string;
		onEnd?: (session: UserSessionRecord) => void;
		onSignOutUser?: (session: UserSessionRecord) => void;
		onUser?: (session: UserSessionRecord) => void;
		ending?: string;
	};

	let { sessions, empty, onEnd, onSignOutUser, onUser, ending, emptyHint, emptyAction }: Props =
		$props();

	const columns = $derived<Column<UserSessionRecord>[]>([
		...(onUser ? [{ key: 'user', label: 'User', min: '16rem', grow: true, cell: userCell }] : []),
		{ key: 'device', label: 'Device', min: '13rem', grow: !onUser, cell: deviceCell },
		{ key: 'signed_in', label: 'Signed in', min: '9rem', cell: signedInCell },
		{ key: 'expires', label: 'Expires', min: '11rem', hideBelow: '64rem', cell: expiresCell },
		...(onEnd
			? [
					{
						key: 'actions',
						label: 'Actions',
						hideLabel: true,
						min: onSignOutUser ? '16rem' : '7rem',
						align: 'end' as const,
						cell: actionsCell
					}
				]
			: [])
	]);
</script>

{#snippet userCell(session: UserSessionRecord)}
	<button
		type="button"
		class="user"
		title={`Only ${session.user.identifier}'s sessions`}
		onclick={() => onUser?.(session)}
	>
		<CellText
			title={session.user.name || session.user.identifier}
			detail={session.user.name ? session.user.identifier : undefined}
		/>
	</button>
{/snippet}

{#snippet deviceCell(session: UserSessionRecord)}
	<CellText
		title={describeUserAgent(session.user_agent)}
		detail={session.ip || 'Unknown address'}
	/>
{/snippet}

{#snippet signedInCell(session: UserSessionRecord)}
	<span class="signed-in">
		<Time value={session.signed_in_at} relative />
		{#if session.provider}
			<span class="via" title={`Signed in with ${session.provider.name}`}>
				<i
					class={session.provider.kind ? markFor(session.provider.kind) : 'ri-key-2-line'}
					aria-hidden="true"
				></i>
				{session.provider.name}
			</span>
		{/if}
	</span>
{/snippet}

{#snippet expiresCell(session: UserSessionRecord)}
	<Time value={session.expires_at} />
{/snippet}

{#snippet actionsCell(session: UserSessionRecord)}
	<span class="actions">
		<Button
			variant="outline"
			title="Sign this session out"
			loading={ending === session.id}
			onclick={() => onEnd?.(session)}
		>
			Sign out
		</Button>
		{#if onSignOutUser}
			<Button
				variant="outline"
				colorPalette="danger"
				title={`End every session ${session.user.identifier} has and revoke their applications' tokens`}
				onclick={() => onSignOutUser(session)}
			>
				Sign out everywhere
			</Button>
		{/if}
	</span>
{/snippet}

<DataTable {columns} rows={sessions} {empty} {emptyHint} {emptyAction} />

<style>
	.user {
		display: flex;
		width: 100%;
		min-width: 0;
		padding: 0;
		border: none;
		background: none;
		color: var(--color-text);
		font: inherit;
		text-align: left;
		cursor: pointer;
	}

	.user:hover :global(.title) {
		text-decoration: underline;
	}

	.user:focus-visible {
		border-radius: var(--radius-sm);
		outline: 2px solid var(--color-focus);
		outline-offset: var(--nudge-2);
	}

	.user > :global(.cell-text) {
		flex: 1;
		min-width: 0;
	}

	.signed-in {
		display: flex;
		flex-direction: column;
		gap: var(--nudge-2);
	}

	.via {
		font: var(--font-body-sm);
		display: inline-flex;
		align-items: center;
		gap: var(--nudge-4);
		color: var(--color-text-hint);
		white-space: nowrap;
	}

	.actions {
		display: inline-flex;
		gap: var(--space-1);
		justify-content: flex-end;
	}
</style>
