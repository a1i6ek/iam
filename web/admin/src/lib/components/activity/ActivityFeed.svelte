<script lang="ts">
	import type { ActivityEvent } from '#lib/api/index.js';
	import { formatDateTime, formatDayHeading, formatTime } from '#lib/utils/format.js';
	import { Badge, EmptyState } from '#lib/ui/index.js';
	import { describe } from './actions';

	type Props = {
		events: ActivityEvent[];
		empty?: string;
	};

	let { events, empty = 'Nothing has happened yet.' }: Props = $props();

	const days = $derived.by(() => {
		const groups: { heading: string; events: ActivityEvent[] }[] = [];

		for (const event of events) {
			const heading = formatDayHeading(event.created_at);
			const last = groups.at(-1);

			if (last?.heading === heading) last.events.push(event);
			else groups.push({ heading, events: [event] });
		}

		return groups;
	});
</script>

{#if events.length === 0}
	<div class="empty">
		<EmptyState icon="ri-history-line" title={empty}>
			What administrators and people do shows here as it happens.
		</EmptyState>
	</div>
{:else}
	{#each days as day (day.heading)}
		<div class="day">{day.heading}</div>

		<ol>
			{#each day.events as event (event.id)}
				{@const said = describe(event)}
				<li>
					<span class="level">
						<Badge size="sm" tone={said.tone} dot>{said.label}</Badge>
					</span>

					<div class="content">
						<p class="primary">
							<b>{said.actor}</b>
							{said.verb}
							{#if said.subject}<span class:name={said.named}>{said.subject}</span>{/if}
							{said.after}
						</p>
						<div class="secondary">
							{#if event.ip}<Badge size="sm">{event.ip}</Badge>{/if}
							{#if said.detail}
								<Badge size="sm" tone={said.tone === 'danger' ? 'danger' : 'neutral'}
									>{said.detail}</Badge
								>
							{/if}
						</div>
					</div>

					<time datetime={event.created_at} title={formatDateTime(event.created_at)}>
						{formatTime(event.created_at)}
					</time>
				</li>
			{/each}
		</ol>
	{/each}
{/if}

<style>
	.empty {
		padding: var(--space-3);
	}

	.day {
		font: var(--font-body-sm);
		padding: var(--space-1) var(--space-4);
		border-bottom: var(--vk-border-width) solid var(--color-secondary-alt);
		background: var(--color-well);
		color: var(--color-text-hint);
	}

	.day:not(:first-child) {
		border-top: var(--vk-border-width) solid var(--color-secondary-alt);
	}

	ol {
		margin: 0;
		padding: 0;
		list-style: none;
	}

	li {
		display: flex;
		align-items: flex-start;
		gap: var(--space-3);
		min-height: 54px;
		padding: var(--space-2) var(--space-4);
		transition: background var(--speed);
	}

	li + li {
		box-shadow: 0 calc(-1 * var(--vk-border-width)) 0 0 var(--color-secondary);
	}

	li:hover {
		background: var(--color-well);
	}

	.level {
		display: flex;
		flex-shrink: 0;
		width: 9.5rem;
		padding-top: var(--vk-border-width);
	}

	.content {
		flex: 1;
		min-width: 0;
	}

	.primary {
		margin: 0;
		color: var(--color-text-hint);
		overflow-wrap: anywhere;
	}

	.primary b,
	.name {
		color: var(--color-text);
		font-weight: var(--font-weight-semibold);
	}

	.secondary {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-1);
		margin-top: var(--space-1);
	}

	.secondary:empty {
		display: none;
	}

	time {
		font: var(--font-body-sm);
		flex-shrink: 0;
		padding-top: var(--nudge-3);
		color: var(--color-text-hint);
		white-space: nowrap;
	}

	@media (max-width: 48rem) {
		li {
			flex-wrap: wrap;
			gap: var(--space-1) var(--space-2);
		}

		.level {
			width: auto;
		}

		time {
			margin-left: auto;
		}

		.content {
			flex-basis: 100%;
			order: 3;
		}
	}
</style>
