<script lang="ts">
	import type { IconName } from '#lib/components/ui/icon.js';

	type Item = {
		label: string;
		detail: string;
		count: number;
		icon: IconName;
		/** How much a count above none asks of the reader. */
		tone: 'danger' | 'warning' | 'neutral';
		href?: string;
	};

	type Props = { items: Item[] };

	let { items }: Props = $props();

	const raised = $derived(items.filter((item) => item.count > 0));

	const tones = {
		danger: 'bg-destructive/10 text-destructive',
		warning: 'bg-(--color-warning)/12 text-(--color-warning)',
		neutral: 'bg-muted text-muted-foreground'
	};
</script>

<!-- eslint-disable svelte/no-navigation-without-resolve -- the caller resolves every address -->

{#if raised.length === 0}
	<div class="flex flex-col items-center gap-2 px-4 py-8 text-center" role="status">
		<span
			class="bg-muted text-muted-foreground flex size-9 items-center justify-center rounded-full"
			aria-hidden="true"
		>
			<i class="ri-checkbox-circle-line text-lg leading-none"></i>
		</span>
		<strong class="text-sm font-medium">Nothing needs attention</strong>
		<span class="text-muted-foreground max-w-60 text-sm">
			No refused sign-ins, locked administrators, blocked accounts or deletions waiting.
		</span>
	</div>
{:else}
	<ul class="m-0 flex list-none flex-col divide-y p-0">
		{#each items as item (item.label)}
			{@const quiet = item.count === 0}
			{#snippet row()}
				<span
					class={[
						'flex size-8 flex-none items-center justify-center rounded-full',
						quiet ? tones.neutral : tones[item.tone]
					]}
					aria-hidden="true"
				>
					<i class="{item.icon} text-base leading-none"></i>
				</span>
				<span class="flex min-w-0 flex-1 flex-col">
					<span class={['truncate text-sm', quiet ? 'text-muted-foreground' : 'font-medium']}>
						{item.label}
					</span>
					<span class="text-muted-foreground truncate text-xs">{item.detail}</span>
				</span>
				<span class={['text-sm tabular-nums', quiet ? 'text-muted-foreground' : 'font-semibold']}>
					{item.count.toLocaleString('en')}
				</span>
				{#if item.href}
					<i class="ri-arrow-right-s-line text-muted-foreground leading-none" aria-hidden="true"
					></i>
				{/if}
			{/snippet}
			<li>
				{#if item.href}
					<a
						class="hover:bg-muted/50 focus-visible:ring-ring/50 flex items-center gap-3 px-4 py-2.5 text-inherit no-underline outline-none focus-visible:ring-3 focus-visible:ring-inset"
						href={item.href}>{@render row()}</a
					>
				{:else}
					<div class="flex items-center gap-3 px-4 py-2.5">{@render row()}</div>
				{/if}
			</li>
		{/each}
	</ul>
{/if}
