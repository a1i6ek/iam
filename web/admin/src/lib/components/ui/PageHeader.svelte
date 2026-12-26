<script lang="ts">
	import type { Snippet } from 'svelte';
	import * as Breadcrumb from '#lib/components/shadcn/breadcrumb/index.js';

	type Crumb = string | { label: string; href: string };

	type Props = {
		crumbs: Crumb[];
		description?: string;
		count?: number;
		meta?: Snippet;
		secondary?: Snippet;
		actions?: Snippet;
	};

	let { crumbs, description, count, meta, secondary, actions }: Props = $props();

	const label = (crumb: Crumb) => (typeof crumb === 'string' ? crumb : crumb.label);

	const trail = $derived(crumbs.slice(0, -1));
</script>

<header class="flex flex-col gap-1.5">
	{#if trail.length > 0}
		<Breadcrumb.Root>
			<Breadcrumb.List>
				{#each trail as crumb, index (index)}
					{#if index > 0}<Breadcrumb.Separator />{/if}
					<Breadcrumb.Item>
						{#if typeof crumb === 'string'}
							<span>{crumb}</span>
						{:else}
							<Breadcrumb.Link href={crumb.href}>{crumb.label}</Breadcrumb.Link>
						{/if}
					</Breadcrumb.Item>
				{/each}
			</Breadcrumb.List>
		</Breadcrumb.Root>
	{/if}

	<div class="flex flex-wrap items-center gap-x-4 gap-y-2">
		<div class="flex min-w-0 flex-1 flex-wrap items-center gap-2">
			<h1 class="m-0 min-w-0 text-2xl font-semibold tracking-tight [overflow-wrap:anywhere]">
				{label(crumbs.at(-1) ?? '')}
			</h1>
			{#if count !== undefined}
				<span
					class="bg-secondary text-secondary-foreground rounded-full px-2 py-0.5 text-xs font-medium tabular-nums"
					title="{count} in total">{count.toLocaleString()}</span
				>
			{/if}
			{#if meta}<div class="flex flex-wrap items-center gap-2">{@render meta()}</div>{/if}
		</div>

		{#if secondary || actions}
			<div class="ml-auto flex flex-wrap items-center gap-2">
				{#if secondary}<div class="flex items-center gap-1">{@render secondary()}</div>{/if}
				{#if secondary && actions}<span class="bg-border h-5 w-px" aria-hidden="true"></span>{/if}
				{#if actions}<div class="flex flex-wrap items-center gap-2">{@render actions()}</div>{/if}
			</div>
		{/if}
	</div>

	{#if description}
		<p class="text-muted-foreground m-0 max-w-3xl text-sm">{description}</p>
	{/if}
</header>
