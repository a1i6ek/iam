<script lang="ts">
	import { CopyButton } from '#lib/ui/index.js';
	import { highlighted, type CodeLanguage } from './highlight.svelte';

	type Props = {
		code: string;
		title?: string;
		copy?: string;
		lang?: CodeLanguage;
	};

	let { code, title, copy = title ?? 'code', lang = 'json' }: Props = $props();

	const highlight = highlighted(
		() => code,
		() => lang
	);
</script>

<div class="code-block" class:titled={title}>
	{#if title}
		<div class="head">
			<span>{title}</span>
			<CopyButton value={code} label={copy} />
		</div>
	{:else}
		<span class="corner"><CopyButton value={code} label={copy} /></span>
	{/if}

	<div class="body">
		{#if highlight.html}
			<!-- Shiki's own output, from code it escaped itself. -->
			<!-- eslint-disable-next-line svelte/no-at-html-tags -->
			{@html highlight.html}
		{:else}
			<pre class="shiki"><code>{code}</code></pre>
		{/if}
	</div>
</div>

<style>
	.code-block {
		position: relative;
		min-width: 0;
		overflow: hidden;
		border: var(--vk-border-width) solid var(--color-border);
		border-radius: var(--radius-box);
		background: var(--color-well);
	}

	.head {
		font: var(--font-heading-sm);
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-2);
		padding: var(--nudge-4) var(--nudge-4) var(--nudge-4) var(--space-3);
		border-bottom: var(--vk-border-width) solid var(--color-border);
		background: var(--color-secondary);
	}

	.corner {
		position: absolute;
		top: var(--nudge-6);
		right: var(--nudge-6);
		z-index: 1;
	}

	.body {
		overflow: auto;
	}

	.body :global(pre.shiki) {
		padding: var(--space-3) var(--space-4);
	}

	.code-block:not(.titled) .body :global(pre.shiki) {
		padding-right: calc(var(--control-height) + var(--space-2));
	}
</style>
