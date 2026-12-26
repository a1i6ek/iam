<script lang="ts">
	import type { Snippet } from 'svelte';

	type Props = {
		boxed?: boolean;
		align?: 'start' | 'center';
		size?: 'sm' | 'md';
		children: Snippet;
	};

	let { boxed = false, align = 'start', children }: Props = $props();
</script>

<p
	class={[
		'note text-muted-foreground m-0 text-sm leading-relaxed',
		align === 'center' && 'text-center',
		boxed && 'bg-muted rounded-lg p-3'
	]}
>
	{@render children()}
</p>

<style>
	.note :global(a),
	.note :global(strong) {
		color: var(--color-text);
	}

	.note :global(button) {
		margin-left: var(--space-1);
		padding: 0;
		border: none;
		background: none;
		color: var(--color-text);
		font: inherit;
		text-decoration: underline;
		text-underline-offset: 3px;
		cursor: pointer;
	}
</style>
