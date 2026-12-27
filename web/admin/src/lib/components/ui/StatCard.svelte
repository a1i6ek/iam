<script lang="ts">
	import type { IconName } from './icon';
	import type { ColorPalette } from './control';
	import type { Delta } from './stat';

	type Props = {
		label: string;
		value: number | string;
		icon: IconName;
		note?: string;
		tone?: ColorPalette;
		href?: string;
		delta?: Delta | null;
		/** While a new range loads: the figure's place held, its label kept. */
		loading?: boolean;
	};

	let {
		label,
		value,
		icon,
		note,
		tone = 'neutral',
		href,
		delta,
		loading = false
	}: Props = $props();

	const arrows = { up: 'ri-arrow-up-line', down: 'ri-arrow-down-line', flat: 'ri-subtract-line' };

	const notes: Record<ColorPalette, string> = {
		neutral: 'text-muted-foreground',
		success: 'text-(--color-success)',
		warning: 'text-(--color-warning)',
		danger: 'text-destructive',
		info: 'text-(--color-info)'
	};
</script>

<!-- eslint-disable svelte/no-navigation-without-resolve -- the caller resolves it -->
<svelte:element
	this={href ? 'a' : 'div'}
	{href}
	data-tone={tone}
	class={[
		'group/stat bg-card text-card-foreground ring-foreground/10 flex min-w-0 flex-col gap-1 rounded-xl px-4 py-3 ring-1 outline-none',
		href &&
			'hover:bg-accent/50 focus-visible:ring-ring/50 transition-colors focus-visible:ring-[3px]'
	]}
>
	<span class="text-muted-foreground flex items-center gap-1.5 text-sm">
		<i class="{icon} text-[15px] leading-none" aria-hidden="true"></i>
		<span class="truncate">{label}</span>
		{#if href}
			<i
				class="ri-arrow-right-s-line ml-auto text-sm leading-none opacity-60 transition-transform group-hover/stat:translate-x-0.5"
				aria-hidden="true"
			></i>
		{/if}
	</span>

	{#if loading}
		<span class="skeleton my-1 block h-6 w-16" aria-hidden="true"></span>
		<span class="skeleton block h-3 w-24" aria-hidden="true"></span>
		<span class="sr-only">Loading</span>
	{:else}
		<span class="flex items-baseline gap-2">
			<strong class="text-2xl font-semibold tracking-tight tabular-nums"
				>{typeof value === 'number' ? value.toLocaleString() : value}</strong
			>
			{#if delta}
				<span
					class={[
						'inline-flex items-center gap-0.5 text-xs font-medium',
						delta.good === true && 'text-(--color-success)',
						delta.good === false && 'text-destructive',
						delta.good === null && 'text-muted-foreground'
					]}
					title={delta.title}
				>
					<i class={arrows[delta.direction]} aria-hidden="true"></i>{delta.text}
					<span class="sr-only">{delta.title}</span>
				</span>
			{/if}
		</span>
		{#if note}<span class={['truncate text-xs', notes[tone]]} title={note}>{note}</span>{/if}
	{/if}
</svelte:element>
