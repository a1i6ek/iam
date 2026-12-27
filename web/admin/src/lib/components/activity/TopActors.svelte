<script lang="ts">
	import type { Overview } from '#lib/api/index.js';
	import { Avatar, Badge, EmptyState, List, ListItem } from '#lib/ui/index.js';

	type Props = {
		actors: Overview['top_actors'];
		href?: (actor: string) => string;
	};

	let { actors, href }: Props = $props();

	const most = $derived(Math.max(1, ...actors.map((actor) => actor.events)));
</script>

{#if actors.length === 0}
	<div class="empty">
		<EmptyState icon="ri-user-star-line" title="No changes in this range">
			Administrators who change something are ranked here.
		</EmptyState>
	</div>
{:else}
	<List look="flush" label="Most active administrators">
		{#each actors as actor (actor.actor)}
			<ListItem href={href?.(actor.actor)}>
				{#snippet lead()}<Avatar />{/snippet}

				<span class="name" title={actor.actor}>{actor.actor}</span>
				<span class="track">
					<span class="fill" style:width="{(actor.events / most) * 100}%"></span>
				</span>

				{#snippet end()}<Badge size="sm">{actor.events.toLocaleString()}</Badge>{/snippet}
			</ListItem>
		{/each}
	</List>
{/if}

<style>
	.empty {
		padding: var(--space-3);
	}

	.name {
		font: var(--font-body);
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.track {
		display: block;
		height: 4px;
		margin-top: var(--space-1);
		overflow: hidden;
		border-radius: var(--radius-lg);
		background: var(--color-secondary);
	}

	.fill {
		display: block;
		height: 100%;
		background: var(--color-border);
	}
</style>
