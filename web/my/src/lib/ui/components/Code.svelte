<script lang="ts">
	import type { Snippet } from 'svelte';

	type Props = {
		children: Snippet;
		tone?: 'default' | 'quiet';
		truncate?: boolean;
		title?: string;
	};

	let { children, tone = 'default', truncate = false, title }: Props = $props();
</script>

<code class={[tone, { truncate }]} {title}>{@render children()}</code>

<style>
	code {
		display: inline-block;
		max-width: 100%;
		padding: var(--nudge-2) var(--nudge-6);
		border-radius: var(--radius-sm);
		background: var(--fill-chip);
		font: var(--font-caption);
		font-family: var(--font-family-mono);
		vertical-align: middle;
		white-space: nowrap;
	}

	.quiet {
		color: var(--color-text-hint);
	}

	.truncate {
		overflow: hidden;
		text-overflow: ellipsis;
	}
</style>
