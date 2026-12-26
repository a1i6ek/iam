<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { ColorPalette } from './control';

	type Props = {
		tone?: ColorPalette;
		dot?: boolean;
		small?: boolean;
		strong?: boolean;
		mono?: boolean;
		title?: string;
		onremove?: () => void;
		removeLabel?: string;
		children: Snippet;
	};

	let {
		tone = 'neutral',
		dot = false,
		small = false,
		strong = false,
		mono = false,
		title,
		onremove,
		removeLabel,
		children
	}: Props = $props();
</script>

<span
	class="label {tone}"
	class:dot
	class:small
	class:strong
	class:mono
	class:removable={onremove}
	{title}
>
	{@render children()}
	{#if onremove}
		<button type="button" class="remove" aria-label={removeLabel} onclick={onremove}>
			<i class="ri-close-line" aria-hidden="true"></i>
		</button>
	{/if}
</span>

<style>
	.label {
		display: inline-flex;
		flex-shrink: 0;
		align-items: center;
		justify-content: center;
		gap: var(--space-1);
		max-width: 100%;
		min-height: 20px;
		padding: 0 var(--space-1);
		border-radius: var(--radius-sm);
		background: var(--secondary);
		color: var(--color-text);
		font-size: var(--font-size-md);
		font-weight: var(--font-weight-regular);
		line-height: var(--line-height-md);
		white-space: nowrap;
	}

	.small {
		min-height: 16px;
		font-size: var(--font-size-sm);
		line-height: var(--line-height-sm);
	}

	.mono {
		font-family: var(--font-family-mono);
	}

	.removable {
		padding-right: 0;
	}

	.remove {
		display: grid;
		place-items: center;
		width: 20px;
		height: 20px;
		padding: 0;
		border: none;
		border-radius: var(--radius-sm);
		background: transparent;
		color: var(--muted-foreground);
		font-size: var(--font-size-md);
		cursor: pointer;
		transition:
			background-color var(--speed-fast),
			color var(--speed-fast);
	}

	.remove:hover {
		background: color-mix(in oklch, var(--destructive) 15%, transparent);
		color: var(--color-danger);
	}

	.remove:focus-visible {
		outline: 2px solid var(--ring);
		outline-offset: calc(-1 * 2px);
	}

	.strong {
		font-size: 0.8em;
		font-weight: var(--font-weight-semibold);
	}

	.label:not(.dot).success {
		background: var(--surface-success);
		color: var(--color-success);
	}

	.label:not(.dot).danger {
		background: var(--surface-danger);
		color: var(--color-danger);
	}

	.label:not(.dot).warning {
		background: var(--surface-warning);
		color: var(--color-warning);
	}

	.label:not(.dot).info {
		background: var(--surface-info);
		color: var(--color-info);
	}

	.dot::before {
		flex-shrink: 0;
		width: 6px;
		height: 6px;
		border-radius: var(--radius-round);
		background: var(--muted-foreground);
		content: '';
	}

	.dot.success::before {
		background: var(--color-success);
	}

	.dot.danger::before {
		background: var(--color-danger);
	}

	.dot.warning::before {
		background: var(--color-warning);
	}

	.dot.info::before {
		background: var(--color-info);
	}
</style>
