<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { ColorPalette } from '../lib/control';
	import type { IconName } from '../lib/icon';

	type Props = {
		tone?: ColorPalette;
		size?: 'sm' | 'md';
		icon?: IconName;
		/** A coloured dot before plain words, for a state in a list. */
		dot?: boolean;
		mono?: boolean;
		title?: string;
		onremove?: () => void;
		removeLabel?: string;
		children: Snippet;
	};

	let {
		tone = 'neutral',
		size = 'md',
		icon,
		dot = false,
		mono = false,
		title,
		onremove,
		removeLabel,
		children
	}: Props = $props();
</script>

<span class={['badge', tone, size, { dot, mono }]} {title}>
	{#if icon}<i class={icon} aria-hidden="true"></i>{/if}
	<span class="words">{@render children()}</span>
	{#if onremove}
		<button type="button" aria-label={removeLabel} onclick={onremove}>
			<i class="ri-close-line" aria-hidden="true"></i>
		</button>
	{/if}
</span>

<style>
	.badge {
		--tone: var(--vk-text-tertiary);

		display: inline-flex;
		align-items: center;
		justify-self: start;
		gap: var(--nudge-2);
		max-width: 100%;
		border-radius: var(--radius-round);
		background: var(--fill-chip);
		color: var(--vk-text-secondary);
		font-weight: var(--font-weight-medium);
		font-variant-numeric: tabular-nums;
		white-space: nowrap;
	}

	.badge i {
		font-size: 1.1em;
	}

	.words {
		overflow: hidden;
		text-overflow: ellipsis;
	}

	.sm {
		height: 20px;
		padding: 0 var(--nudge-7);
		font-size: var(--font-size-xs);
		line-height: var(--line-height-md);
	}

	.md {
		height: 24px;
		padding: 0 var(--nudge-9);
		font-size: var(--font-size-sm);
	}

	.success {
		--tone: var(--vk-success);

		background: var(--vk-success-soft);
		color: var(--vk-success-text);
	}

	.warning {
		--tone: var(--vk-warning);

		background: var(--vk-warning-soft);
		color: var(--vk-warning-text);
	}

	.danger {
		--tone: var(--vk-danger);

		background: var(--vk-danger-soft);
		color: var(--vk-danger-text);
	}

	.info {
		--tone: var(--vk-brand);

		background: color-mix(in srgb, var(--vk-brand) 14%, transparent);
		color: var(--vk-info-text);
	}

	.dot {
		gap: var(--nudge-6);
		padding: 0;
		background: none;
		color: var(--color-text);
		font-weight: var(--font-weight-regular);
	}

	.dot::before {
		flex: none;
		width: 8px;
		height: 8px;
		border-radius: var(--radius-round);
		background: var(--tone);
		content: '';
	}

	.mono {
		border-radius: var(--radius-sm);
		font-family: var(--font-family-mono);
		font-weight: var(--font-weight-regular);
	}

	button {
		display: grid;
		flex: none;
		place-items: center;
		width: 16px;
		height: 16px;
		margin-right: calc(-1 * var(--nudge-3));
		padding: 0;
		border: 0;
		border-radius: var(--radius-round);
		background: none;
		color: inherit;
		cursor: pointer;
	}

	button:hover {
		background: var(--vk-danger-soft);
		color: var(--vk-danger-text);
	}
</style>
