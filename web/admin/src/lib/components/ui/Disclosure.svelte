<script lang="ts">
	import type { Snippet } from 'svelte';
	import * as Collapsible from '#lib/components/shadcn/collapsible/index.js';

	type Props = {
		title: string;
		description?: string;
		open?: boolean;
		children: Snippet;
	};

	let { title, description, open = $bindable(false), children }: Props = $props();
</script>

<Collapsible.Root bind:open class="group/disclosure rounded-lg border">
	<Collapsible.Trigger
		class="hover:bg-muted/50 focus-visible:ring-ring/50 flex w-full items-start gap-2 rounded-lg px-3 py-2.5 text-left outline-none focus-visible:ring-[3px]"
	>
		<i
			class="ri-arrow-right-s-line text-muted-foreground mt-0.5 text-base leading-none transition-transform group-data-[state=open]/disclosure:rotate-90"
			aria-hidden="true"
		></i>
		<span class="flex min-w-0 flex-col gap-0.5">
			<strong class="text-sm font-medium">{title}</strong>
			{#if description}<span class="text-muted-foreground text-sm">{description}</span>{/if}
		</span>
	</Collapsible.Trigger>
	<Collapsible.Content class="flex flex-col gap-4 border-t px-3 py-3">
		{@render children()}
	</Collapsible.Content>
</Collapsible.Root>
