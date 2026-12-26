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

<code
	class={[
		'bg-muted inline-flex max-w-full items-center rounded-md px-1.5 py-0.5 align-middle font-mono text-[0.8125rem] whitespace-nowrap',
		tone === 'quiet' ? 'text-muted-foreground' : 'text-foreground',
		truncate && 'inline-block truncate'
	]}
	{title}>{@render children()}</code
>
