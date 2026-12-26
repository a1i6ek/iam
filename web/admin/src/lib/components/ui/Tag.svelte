<script lang="ts">
	import type { Snippet } from 'svelte';
	import { badgeVariants } from '#lib/components/shadcn/badge/index.js';
	import { cn } from '#lib/utils.js';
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

	const tones: Record<ColorPalette, string> = {
		neutral: '',
		success: 'bg-(--color-success)/10 text-(--color-success)',
		danger: 'bg-destructive/10 text-destructive',
		warning: 'bg-(--color-warning)/10 text-(--color-warning)',
		info: 'bg-(--color-info)/10 text-(--color-info)'
	};

	const dots: Record<ColorPalette, string> = {
		neutral: 'bg-muted-foreground',
		success: 'bg-(--color-success)',
		danger: 'bg-destructive',
		warning: 'bg-(--color-warning)',
		info: 'bg-(--color-info)'
	};
</script>

<span
	class={cn(
		badgeVariants({ variant: dot ? 'outline' : 'secondary' }),
		'max-w-full rounded-full font-normal',
		!dot && tones[tone],
		small ? 'h-4 px-1.5 text-[0.7rem]' : 'h-5',
		strong && 'font-semibold',
		mono && 'font-mono',
		onremove && 'pr-0.5'
	)}
	{title}
>
	{#if dot}<span class={['size-1.5 flex-none rounded-full', dots[tone]]}></span>{/if}
	<span class="truncate">{@render children()}</span>
	{#if onremove}
		<button
			type="button"
			class="text-muted-foreground hover:bg-destructive/15 hover:text-destructive focus-visible:ring-ring/50 grid size-4 place-items-center rounded-full outline-none focus-visible:ring-2"
			aria-label={removeLabel}
			onclick={onremove}
		>
			<i class="ri-close-line text-xs leading-none" aria-hidden="true"></i>
		</button>
	{/if}
</span>
