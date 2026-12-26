<script lang="ts">
	import type { Snippet } from 'svelte';
	import { badgeVariants } from '#lib/components/shadcn/badge/index.js';
	import { cn } from '#lib/utils.js';

	type Props = {
		title: string;
		onclear: () => void;
		children: Snippet;
	};

	let { title, onclear, children }: Props = $props();
</script>

<button
	type="button"
	class={cn(
		badgeVariants({ variant: 'outline' }),
		'hover:bg-muted h-6 cursor-pointer gap-1 rounded-full pr-1 font-normal'
	)}
	{title}
	onclick={onclear}
>
	<span class="truncate">{@render children()}</span>
	<i class="ri-close-line text-muted-foreground text-sm leading-none" aria-hidden="true"></i>
</button>
