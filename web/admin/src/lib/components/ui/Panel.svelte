<script lang="ts">
	import type { Snippet } from 'svelte';
	import * as Card from '#lib/components/shadcn/card/index.js';
	import type { IconName } from './icon';

	type Props = {
		title: string;
		description?: string;
		icon?: IconName;
		meta?: Snippet;
		footer?: Snippet;
		flush?: boolean;
		children: Snippet;
	};

	let { title, description, icon, meta, footer, flush = false, children }: Props = $props();

	const uid = $props.id();
</script>

<Card.Root class={['min-w-0', flush && !footer && 'pb-0']} aria-labelledby="panel-{uid}">
	<Card.Header>
		<Card.Title id="panel-{uid}" class="flex min-w-0 items-center gap-2">
			{#if icon}<i class="{icon} text-muted-foreground text-base leading-none" aria-hidden="true"
				></i>{/if}
			<h2 class="m-0 truncate text-base font-medium">{title}</h2>
		</Card.Title>
		{#if description}<Card.Description>{description}</Card.Description>{/if}
		{#if meta}<Card.Action class="flex items-center gap-1">{@render meta()}</Card.Action>{/if}
	</Card.Header>

	<Card.Content class={flush ? 'flex flex-col border-t px-0' : 'flex min-w-0 flex-col gap-4'}>
		{@render children()}
	</Card.Content>

	{#if footer}
		<Card.Footer class="justify-end gap-2 max-[30rem]:*:flex-1">{@render footer()}</Card.Footer>
	{/if}
</Card.Root>
