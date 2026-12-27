<script lang="ts">
	import type { Snippet } from 'svelte';

	type Props = {
		title: string;
		onclear: () => void;
		children: Snippet;
	};

	let { title, onclear, children }: Props = $props();
</script>

<button type="button" {title} onclick={onclear}>
	<span>{@render children()}</span>
	<i class="ri-close-line" aria-hidden="true"></i>
</button>

<style>
	button {
		display: inline-flex;
		align-items: center;
		gap: var(--space-1);
		max-width: 100%;
		height: 28px;
		margin: 0;
		padding: 0 var(--space-2) 0 var(--space-3);
		border: 0;
		border-radius: var(--radius-round);
		background: var(--vk-info-soft);
		color: var(--vk-info-text);
		font: var(--font-body-sm);
		cursor: pointer;
	}

	button:hover {
		background: var(--vk-info-soft-hover);
	}

	span {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
</style>
