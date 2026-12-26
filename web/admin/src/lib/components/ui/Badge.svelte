<script lang="ts">
	import type { Snippet } from 'svelte';
	import { badgeVariants } from '#lib/components/shadcn/badge/index.js';
	import { cn } from '#lib/utils.js';
	import type { IconName } from './icon';

	type Props = {
		tone?: 'neutral' | 'success' | 'warning' | 'danger' | 'info';
		size?: 'sm' | 'md';
		icon?: IconName;
		/** Kept for the callers: shadcn's badges are never upper case. */
		verbatim?: boolean;
		children: Snippet;
	};

	let { tone = 'neutral', size = 'md', icon, children }: Props = $props();

	const tones = {
		neutral: badgeVariants({ variant: 'secondary' }),
		danger: badgeVariants({ variant: 'destructive' }),
		success: 'bg-(--color-success)/10 text-(--color-success)',
		warning: 'bg-(--color-warning)/10 text-(--color-warning)',
		info: 'bg-(--color-info)/10 text-(--color-info)'
	};
</script>

<span
	class={cn(
		badgeVariants({ variant: 'secondary' }),
		tones[tone],
		'tabular-nums',
		size === 'sm' && 'h-4 px-1.5 text-[0.7rem]'
	)}
>
	{#if icon}<i class="{icon} text-[1.1em] leading-none" aria-hidden="true"></i>{/if}
	{@render children()}
</span>
