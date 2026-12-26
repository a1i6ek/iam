<script lang="ts">
	import type { Snippet } from 'svelte';

	type Props = {
		lead?: Snippet;
		title?: string;
		description?: string;
		end?: Snippet;
		children?: Snippet;
		href?: string;
	};

	let { lead, title, description, end, children, href }: Props = $props();

	const item =
		'flex min-h-13 flex-wrap items-center gap-2.5 px-3 py-2.5 text-sm [overflow-wrap:anywhere] sm:flex-nowrap';
</script>

{#snippet row()}
	{#if lead}<span class="inline-flex flex-none items-center gap-1">{@render lead()}</span>{/if}
	<div class="flex min-w-0 flex-1 flex-col gap-0.5">
		{#if title}<span class="leading-snug font-medium">{title}</span>{/if}
		{#if description}<span class="text-muted-foreground leading-normal">{description}</span>{/if}
		{@render children?.()}
	</div>
	{#if end}<span class="ml-auto inline-flex flex-none items-center gap-1">{@render end()}</span
		>{/if}
{/snippet}

{#if href}
	<li>
		<!-- eslint-disable svelte/no-navigation-without-resolve -- the caller resolves it -->
		<a
			class="{item} hover:bg-muted/50 focus-visible:ring-ring/50 text-inherit no-underline transition-colors outline-none focus-visible:ring-[3px] focus-visible:ring-inset"
			{href}>{@render row()}</a
		>
	</li>
{:else}
	<li class={item}>{@render row()}</li>
{/if}
