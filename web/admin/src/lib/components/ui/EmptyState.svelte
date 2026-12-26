<script lang="ts">
	import type { Snippet } from 'svelte';
	import * as Empty from '#lib/components/shadcn/empty/index.js';
	import type { IconName } from './icon';

	type Props = {
		icon: IconName;
		title: string;
		size?: 'md' | 'lg';
		children?: Snippet;
		actions?: Snippet;
	};

	let { icon, title, size = 'md', children, actions }: Props = $props();
</script>

<Empty.Root class={size === 'lg' ? 'py-16' : 'gap-4 py-10'}>
	<Empty.Header>
		<Empty.Media variant="icon">
			<i class="{icon} text-base leading-none" aria-hidden="true"></i>
		</Empty.Media>
		<Empty.Title>{title}</Empty.Title>
		{#if children}<Empty.Description>{@render children()}</Empty.Description>{/if}
	</Empty.Header>
	{#if actions}
		<Empty.Content class="flex-row justify-center">{@render actions()}</Empty.Content>
	{/if}
</Empty.Root>
