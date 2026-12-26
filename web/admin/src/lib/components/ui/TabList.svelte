<script module lang="ts">
	import type { IconName } from './icon';

	export type Tab = {
		value: string;
		label: string;
		icon?: IconName;
		count?: number;
		disabled?: boolean;
	};
</script>

<script lang="ts">
	import * as Shadcn from '#lib/components/shadcn/tabs/index.js';

	type Props = {
		tabs: Tab[];
		value: string;
		label: string;
		/** Names the tabs' panels when there are some (Tabs); a strip that only
		    changes what one list shows has none. */
		panelId?: (value: string) => string;
		tabId?: (value: string) => string;
		onchange?: (value: string) => void;
	};

	let { tabs, value = $bindable(), label, panelId, tabId, onchange }: Props = $props();
</script>

<Shadcn.Root
	{value}
	onValueChange={(next) => {
		value = next;
		onchange?.(next);
	}}
	class="max-w-full min-w-0"
>
	<Shadcn.List aria-label={label} class="max-w-full justify-start overflow-x-auto">
		{#each tabs as tab (tab.value)}
			<Shadcn.Trigger
				value={tab.value}
				id={tabId?.(tab.value)}
				aria-controls={panelId?.(tab.value)}
				disabled={tab.disabled}
				class="flex-none px-2.5"
			>
				{#if tab.icon}<i class="{tab.icon} text-base leading-none" aria-hidden="true"></i>{/if}
				{tab.label}
				{#if tab.count !== undefined}
					<span class="bg-muted-foreground/15 rounded-full px-1.5 text-xs tabular-nums"
						>{tab.count}</span
					>
				{/if}
			</Shadcn.Trigger>
		{/each}
	</Shadcn.List>
</Shadcn.Root>
