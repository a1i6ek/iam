<script lang="ts">
	import type { Snippet } from 'svelte';
	import * as Tooltip from '#lib/components/shadcn/tooltip/index.js';

	type Props = {
		label: string;
		placement?: 'top' | 'bottom' | 'left' | 'right';
		disabled?: boolean;
		children: Snippet<[() => Record<string, unknown>]>;
	};

	let { label, placement = 'bottom', disabled = false, children }: Props = $props();
</script>

<Tooltip.Provider delayDuration={250} {disabled}>
	<Tooltip.Root>
		<Tooltip.Trigger>
			{#snippet child({ props })}
				{@render children(() => props)}
			{/snippet}
		</Tooltip.Trigger>
		<Tooltip.Content side={placement} sideOffset={6}>{label}</Tooltip.Content>
	</Tooltip.Root>
</Tooltip.Provider>
