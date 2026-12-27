<script module lang="ts">
	export type Delta = {
		text: string;
		direction: 'up' | 'down' | 'flat';
		/** Whether the change is welcome; null where it is neither. */
		good: boolean | null;
		title: string;
	};
</script>

<script lang="ts">
	import type { ColorPalette } from '../lib/control';
	import type { IconName } from '../lib/icon';
	import Skeleton from './Skeleton.svelte';

	type Props = {
		label: string;
		value: number | string;
		icon: IconName;
		note?: string;
		tone?: ColorPalette;
		href?: string;
		delta?: Delta | null;
		/** While a new range loads: the figure's place held, its label kept. */
		loading?: boolean;
	};

	let {
		label,
		value,
		icon,
		note,
		tone = 'neutral',
		href,
		delta,
		loading = false
	}: Props = $props();

	const arrows = { up: 'ri-arrow-up-line', down: 'ri-arrow-down-line', flat: 'ri-subtract-line' };
</script>

<!-- eslint-disable svelte/no-navigation-without-resolve -- the caller resolves it -->
<svelte:element this={href ? 'a' : 'div'} {href} class="stat" data-tone={tone}>
	<span class="label">
		<i class={icon} aria-hidden="true"></i>
		<span class="name">{label}</span>
		{#if href}<i class="ri-arrow-right-s-line go" aria-hidden="true"></i>{/if}
	</span>

	{#if loading}
		<Skeleton height="28px" width="4rem" />
		<Skeleton height="16px" width="6rem" />
		<span class="sr-only">Loading</span>
	{:else}
		<span class="figure">
			<strong>{typeof value === 'number' ? value.toLocaleString() : value}</strong>
			{#if delta}
				<span class="delta" data-good={delta.good} title={delta.title}>
					<i class={arrows[delta.direction]} aria-hidden="true"></i>{delta.text}
					<span class="sr-only">{delta.title}</span>
				</span>
			{/if}
		</span>
		{#if note}<span class="note" title={note}>{note}</span>{/if}
	{/if}
</svelte:element>

<style>
	.stat {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
		min-width: 0;
		padding: var(--space-3) var(--space-4);
		border-radius: var(--radius-surface);
		background: var(--color-surface);
		box-shadow: var(--shadow-card);
		color: var(--color-text);
		text-decoration: none;
	}

	a.stat {
		transition: background-color var(--speed);
	}

	a.stat:hover {
		background: linear-gradient(var(--vk-hover), var(--vk-hover)) var(--color-surface);
		text-decoration: none;
	}

	.label {
		display: flex;
		align-items: center;
		gap: var(--nudge-6);
		color: var(--color-text-hint);
		font: var(--font-body-sm);
	}

	.go {
		margin-left: auto;
	}

	.figure {
		display: flex;
		align-items: baseline;
		gap: var(--space-2);
	}

	strong {
		font: var(--font-heading-xl);
		font-variant-numeric: tabular-nums;
	}

	.name,
	.note {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.delta,
	.note {
		color: var(--color-text-hint);
		font: var(--font-caption);
	}

	.delta[data-good='true'],
	[data-tone='success'] .note {
		color: var(--vk-success-text);
	}

	.delta[data-good='false'],
	[data-tone='danger'] .note {
		color: var(--vk-danger-text);
	}

	[data-tone='warning'] .note {
		color: var(--vk-warning-text);
	}

	[data-tone='info'] .note {
		color: var(--vk-info-text);
	}
</style>
