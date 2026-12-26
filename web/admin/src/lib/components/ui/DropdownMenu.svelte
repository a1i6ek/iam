<script lang="ts">
	import type { Snippet } from 'svelte';
	import * as Menu from '#lib/components/shadcn/dropdown-menu/index.js';
	import * as Tooltip from '#lib/components/shadcn/tooltip/index.js';
	import { cn } from '#lib/utils.js';
	import { controlClass } from './control';

	type Props = {
		label: string;
		trigger: Snippet;
		children: Snippet;
		shape?: 'icon' | 'avatar' | 'labelled';
		width?: string;
	};

	let { label, trigger, children, shape = 'icon', width = '17rem' }: Props = $props();
</script>

<Menu.Root>
	<Tooltip.Provider delayDuration={250} disabled={shape === 'labelled'}>
		<Tooltip.Root>
			<Tooltip.Trigger>
				{#snippet child({ props: tooltip })}
					<Menu.Trigger {...tooltip}>
						{#snippet child({ props })}
							<button
								{...props}
								type="button"
								class={cn(
									controlClass({ variant: 'ghost', iconOnly: shape !== 'labelled' }),
									'aria-expanded:bg-accent',
									shape === 'avatar' &&
										'hover:ring-ring/30 aria-expanded:ring-ring/50 rounded-full p-0 hover:bg-transparent hover:ring-2 aria-expanded:bg-transparent aria-expanded:ring-2',
									shape === 'labelled' && 'max-w-64 font-semibold'
								)}
								data-icon={shape === 'labelled' ? undefined : 'true'}
								aria-label={label}
							>
								{@render trigger()}
							</button>
						{/snippet}
					</Menu.Trigger>
				{/snippet}
			</Tooltip.Trigger>
			<Tooltip.Content side="bottom" sideOffset={6}>{label}</Tooltip.Content>
		</Tooltip.Root>
	</Tooltip.Provider>

	<Menu.Content
		align="end"
		sideOffset={6}
		class="w-(--menu-width) max-w-[calc(100vw-2rem)]"
		style={`--menu-width: ${width}`}
	>
		{@render children()}
	</Menu.Content>
</Menu.Root>
