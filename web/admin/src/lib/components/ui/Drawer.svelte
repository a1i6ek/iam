<script lang="ts">
	import type { Snippet } from 'svelte';
	import * as Sheet from '#lib/components/shadcn/sheet/index.js';
	import IconButton from './IconButton.svelte';

	type Props = {
		open: boolean;
		title: string;
		subtitle?: string;
		children: Snippet;
		actions?: Snippet;
		onclose?: () => void;
	};

	let { open = $bindable(false), title, subtitle, children, actions, onclose }: Props = $props();
</script>

<Sheet.Root
	bind:open
	onOpenChange={(next) => {
		if (!next) onclose?.();
	}}
>
	<Sheet.Content side="right" showCloseButton={false} class="w-full gap-0 p-0 sm:max-w-lg">
		<header class="flex items-start gap-3 border-b py-4 pr-4 pl-6">
			<div class="min-w-0 flex-1">
				<Sheet.Title class="text-base font-semibold [overflow-wrap:anywhere]">{title}</Sheet.Title>
				{#if subtitle}
					<Sheet.Description class="text-muted-foreground mt-0.5 text-sm"
						>{subtitle}</Sheet.Description
					>
				{/if}
			</div>
			<IconButton icon="ri-close-line" label="Close" onclick={() => (open = false)} />
		</header>

		<div class="min-h-0 flex-1 overflow-y-auto px-6 py-5">{@render children()}</div>

		{#if actions}
			<footer class="flex justify-end gap-2 border-t px-6 py-3">{@render actions()}</footer>
		{/if}
	</Sheet.Content>
</Sheet.Root>
