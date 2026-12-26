<script lang="ts">
	import type { IconName } from '#lib/components/ui/icon.js';

	type Item = {
		label: string;
		value: number;
		detail?: string;
		icon: IconName;
		href?: string;
	};

	type Props = { items: Item[] };

	let { items }: Props = $props();
</script>

<!-- eslint-disable svelte/no-navigation-without-resolve -- the caller resolves every address -->

<ul
	class="m-0 grid list-none grid-cols-2 gap-px overflow-hidden rounded-lg border bg-(--color-border) p-0"
>
	{#each items as item (item.label)}
		{#snippet body()}
			<span class="text-muted-foreground flex items-center gap-1.5 text-xs">
				<i class="{item.icon} text-sm leading-none" aria-hidden="true"></i>
				{item.label}
			</span>
			<span class="flex items-baseline gap-1.5">
				<span class="text-lg font-semibold tracking-tight tabular-nums">
					{item.value.toLocaleString('en')}
				</span>
				{#if item.detail}
					<span class="text-muted-foreground truncate text-xs">{item.detail}</span>
				{/if}
			</span>
		{/snippet}
		<li class="bg-card flex min-w-0 last:odd:col-span-2">
			{#if item.href}
				<a
					class="hover:bg-muted/50 flex-1 focus-visible:ring-ring/50 flex min-w-0 flex-col gap-1 px-3 py-2.5 text-inherit no-underline outline-none focus-visible:ring-3 focus-visible:ring-inset"
					href={item.href}>{@render body()}</a
				>
			{:else}
				<div class="flex min-w-0 flex-1 flex-col gap-1 px-3 py-2.5">{@render body()}</div>
			{/if}
		</li>
	{/each}
</ul>
