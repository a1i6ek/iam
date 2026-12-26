<script lang="ts">
	import type { Snippet } from 'svelte';
	import * as Breadcrumb from '#lib/components/shadcn/breadcrumb/index.js';
	import CopyButton from './CopyButton.svelte';

	type Crumb = { label: string; href: string };

	type Props = {
		trail: Crumb[];
		title: string;
		mark: Snippet;
		tags?: Snippet;
		identifier: { value: string; label: string };
		description?: string;
		actions?: Snippet;
	};

	let { trail, title, mark, tags, identifier, description, actions }: Props = $props();
</script>

<header class="flex flex-col gap-3">
	<Breadcrumb.Root>
		<Breadcrumb.List>
			{#each trail as crumb, index (crumb.href)}
				{#if index > 0}<Breadcrumb.Separator />{/if}
				<Breadcrumb.Item>
					<Breadcrumb.Link href={crumb.href}>{crumb.label}</Breadcrumb.Link>
				</Breadcrumb.Item>
			{/each}
		</Breadcrumb.List>
	</Breadcrumb.Root>

	<div class="flex flex-wrap items-start justify-between gap-4">
		<div class="flex min-w-0 items-center gap-3">
			<span class="flex flex-none">{@render mark()}</span>
			<div class="flex min-w-0 flex-col gap-1">
				<div class="flex min-w-0 flex-wrap items-center gap-2">
					<h1 class="m-0 min-w-0 text-2xl font-semibold tracking-tight [overflow-wrap:anywhere]">
						{title}
					</h1>
					{#if tags}<div class="flex flex-wrap items-center gap-1.5">{@render tags()}</div>{/if}
				</div>
				<div
					class="text-muted-foreground flex min-w-0 flex-wrap items-center gap-x-3 gap-y-1 text-sm"
				>
					<span class="inline-flex min-w-0 items-center gap-0.5">
						<code
							class="bg-muted truncate rounded-md px-1.5 py-0.5 font-mono text-xs"
							title={identifier.label}>{identifier.value}</code
						>
						<CopyButton value={identifier.value} label={identifier.label} />
					</span>
					{#if description}
						<span class="min-w-0 truncate" title={description}>{description}</span>
					{/if}
				</div>
			</div>
		</div>
		{#if actions}<div class="flex flex-wrap items-center gap-2">{@render actions()}</div>{/if}
	</div>
</header>
