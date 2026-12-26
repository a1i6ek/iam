<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { IconName } from './icon';

	type Props = {
		tone?: 'neutral' | 'success' | 'warning' | 'danger' | 'info';
		size?: 'sm' | 'md';
		icon?: IconName;
		verbatim?: boolean;
		children: Snippet;
	};

	let { tone = 'neutral', size = 'md', icon, verbatim = false, children }: Props = $props();
</script>

<span class={['badge', tone, size, verbatim && 'verbatim']}>
	{#if icon}<i class={icon} aria-hidden="true"></i>{/if}
	{@render children()}
</span>

<style>
	.badge {
		display: inline-flex;
		align-items: center;
		justify-self: start;
		gap: var(--nudge-2);
		border-radius: var(--radius-sm);
		font-weight: var(--font-weight-semibold);
		font-variant-numeric: tabular-nums;
		text-transform: uppercase;
		white-space: nowrap;
	}

	.verbatim {
		text-transform: none;
	}

	.badge i {
		font-size: 1.1em;
	}

	.sm {
		height: 16px;
		padding: 0 var(--nudge-4);
		font-size: var(--font-size-sm);
	}

	.md {
		height: 20px;
		padding: 0 var(--nudge-4);
		font-size: var(--font-size-sm);
	}

	.neutral {
		background: var(--secondary);
		color: var(--color-text-hint);
	}

	.success {
		background: var(--surface-success);
		color: var(--color-success);
	}

	.warning {
		background: var(--surface-warning);
		color: var(--color-warning);
	}

	.danger {
		background: var(--surface-danger);
		color: var(--color-danger);
	}

	.info {
		background: var(--surface-info);
		color: var(--color-info);
	}
</style>
