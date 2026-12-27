<script lang="ts">
	import type { AdminSession } from '#lib/api/index.js';
	import { Badge, Button, List, ListItem, Thumb } from '#lib/ui/index.js';
	import { describeUserAgent, formatDateTime, formatRelative } from '#lib/utils/format.js';

	type Props = {
		sessions: AdminSession[];
		limit?: number;
		bordered?: boolean;
		onEnd?: (session: AdminSession) => void;
		ending?: string | null;
	};

	let { sessions, limit, bordered = false, onEnd, ending = null }: Props = $props();

	const shown = $derived(
		[...sessions]
			.sort(
				(a, b) =>
					Number(b.current) - Number(a.current) ||
					Number(b.active) - Number(a.active) ||
					b.created_at.localeCompare(a.created_at)
			)
			.slice(0, limit)
	);

	const mobile = (agent: string) => /iPhone|iPad|Android|Mobile/.test(agent);
</script>

{#if shown.length === 0}
	<p class="empty">No sessions recorded.</p>
{:else}
	<List look={bordered ? 'box' : 'flush'} label="Sessions">
		{#each shown as session (session.id)}
			<ListItem title={describeUserAgent(session.user_agent)}>
				{#snippet lead()}
					<Thumb icon={mobile(session.user_agent) ? 'ri-smartphone-line' : 'ri-computer-line'} />
				{/snippet}

				<span class="meta">
					<span class="ip">{session.ip || '—'}</span>
					<time datetime={session.created_at} title={formatDateTime(session.created_at)}>
						signed in {formatRelative(session.created_at)}
					</time>
				</span>

				{#snippet end()}
					{#if session.current}
						<Badge size="sm" tone="info">This device</Badge>
					{:else if session.active && onEnd}
						<Button
							variant="outline"
							colorPalette="danger"
							loading={ending === session.id}
							disabled={ending !== null}
							onclick={() => onEnd(session)}
						>
							Sign out
						</Button>
					{:else}
						<Badge size="sm" tone={session.active ? 'success' : 'neutral'} dot>
							{session.active ? 'Active' : 'Ended'}
						</Badge>
					{/if}
				{/snippet}
			</ListItem>
		{/each}
	</List>
{/if}

<style>
	.empty {
		margin: 0;
		padding: var(--space-4);
		color: var(--color-text-hint);
	}

	.meta {
		font: var(--font-caption);
		display: flex;
		flex-wrap: wrap;
		gap: 0 var(--space-2);
		color: var(--color-text-hint);
	}

	.ip {
		font-family: var(--font-family-mono);
	}
</style>
