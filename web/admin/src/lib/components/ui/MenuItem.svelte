<script lang="ts">
	import * as Menu from '#lib/components/shadcn/dropdown-menu/index.js';
	import type { IconName } from './icon';

	type Props = {
		/** Names the item; kept for the callers, the menu needs none. */
		value: string;
		icon: IconName;
		label: string;
		description?: string;
		href?: string;
		danger?: boolean;
		onSelect?: () => void;
	};

	let { icon, label, description, href, danger = false, onSelect }: Props = $props();
</script>

{#snippet content()}
	<i class="{icon} text-base leading-none" aria-hidden="true"></i>
	<span class="flex min-w-0 flex-1 flex-col leading-snug">
		{label}
		{#if description}
			<small class="text-muted-foreground truncate text-xs">{description}</small>
		{/if}
	</span>
	{#if href}
		<i class="ri-external-link-line text-muted-foreground ml-auto text-sm" aria-hidden="true"></i>
	{/if}
{/snippet}

{#if href}
	<Menu.Item class="py-1.5">
		{#snippet child({ props })}
			<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -->
			<a {...props} {href} target="_blank" rel="noreferrer noopener">{@render content()}</a>
		{/snippet}
	</Menu.Item>
{:else}
	<Menu.Item class="py-1.5" variant={danger ? 'destructive' : 'default'} {onSelect}>
		{@render content()}
	</Menu.Item>
{/if}
