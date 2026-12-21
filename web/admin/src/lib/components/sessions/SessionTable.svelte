<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { UserSessionRecord } from '#lib/api/index.js';
	import { Button, CellText, DataTable, Time, type Column } from '#lib/components/ui/index.js';
	import { markFor } from '#lib/components/social/providers.js';
	import { describeUserAgent } from '#lib/utils/format.js';

	type Props = {
		emptyHint?: string;
		emptyAction?: Snippet;
		sessions: UserSessionRecord[];
		empty: string;
		onEnd?: (session: UserSessionRecord) => void;
		onSignOutUser?: (session: UserSessionRecord) => void;
		/** Without it there is no User column: the sessions are one user's. */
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

	/** A phone or a tablet, by what its browser says it runs on. */
	function isMobile(agent: string): boolean {
		return /iPhone|iPad|Android|Mobile/.test(agent);
	}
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
	<span class="device">
		<span class="icon">
			<i
				class={isMobile(session.user_agent) ? 'ri-smartphone-line' : 'ri-computer-line'}
				aria-hidden="true"
			></i>
		</span>
		<CellText
			title={describeUserAgent(session.user_agent)}
			detail={session.ip || 'Unknown address'}
		/>
	</span>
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
	<span class="quiet"><Time value={session.expires_at} /></span>
{/snippet}

{#snippet actionsCell(session: UserSessionRecord)}
	<span class="actions">
		<Button
			variant="subtle"
			title="Sign this session out"
			loading={ending === session.id}
			onclick={() => onEnd?.(session)}
		>
			Sign out
		</Button>
		{#if onSignOutUser}
			<Button
				variant="subtle"
				colorPalette="danger"
				title={`End every session ${session.user.identifier} has and revoke their applications' tokens`}
				onclick={() => onSignOutUser(session)}
			>
				<i class="ri-logout-box-r-line" aria-hidden="true"></i>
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
		outline: var(--ds-border-width-focused) solid var(--ds-border-focused);
		outline-offset: var(--nudge-2);
	}

	.device {
		display: flex;
		align-items: center;
		gap: var(--space-3);
		min-width: 0;
	}

	.device > :global(.cell-text) {
		flex: 1;
		min-width: 0;
	}

	.icon {
		display: grid;
		flex: none;
		place-items: center;
		width: 32px;
		height: 32px;
		border-radius: var(--radius-control-sm);
		background: var(--color-field);
		color: var(--color-text-hint);
		font-size: var(--icon-md);
	}

	.signed-in {
		display: flex;
		flex-direction: column;
		gap: var(--nudge-2);
	}

	.via {
		display: inline-flex;
		align-items: center;
		gap: var(--nudge-4);
		color: var(--color-text-hint);
		font-size: var(--font-size-md);
		white-space: nowrap;
	}

	.quiet {
		color: var(--color-text-hint);
	}

	.actions {
		display: inline-flex;
		gap: var(--space-1);
		justify-content: flex-end;
	}
</style>
