<script lang="ts">
	import type { IconName } from './icon';
	import { Portal } from '@ark-ui/svelte/portal';
	import { Tooltip } from '@ark-ui/svelte/tooltip';
	import type { ControlProps, Size } from './control';
	import Spinner from './Spinner.svelte';

	type Props = Omit<ControlProps, 'icon'> & {
		icon: IconName;
		label: string;
		placement?: 'top' | 'bottom' | 'left' | 'right';
		expanded?: boolean;
		controls?: string;
		onclick?: () => void;
	};

	let {
		icon,
		label,
		size = 'md',
		variant = 'ghost',
		colorPalette = 'neutral',
		loading = false,
		disabled = false,
		placement = 'bottom',
		expanded,
		controls,
		onclick
	}: Props = $props();

	const glyph: Record<Size, number> = { sm: 16, md: 18, lg: 20 };
</script>

<Tooltip.Root
	openDelay={250}
	closeDelay={80}
	positioning={{ placement, gutter: 6, strategy: 'fixed' }}
>
	<Tooltip.Trigger
		type="button"
		class="control"
		data-icon="true"
		data-size={size}
		data-variant={variant}
		data-palette={colorPalette}
		data-loading={loading || undefined}
		aria-busy={loading || undefined}
		aria-label={label}
		aria-expanded={expanded}
		aria-controls={controls}
		disabled={disabled || loading}
		{onclick}
	>
		{#if loading}
			<Spinner size={size === 'lg' ? 'md' : 'sm'} />
		{:else}
			<i class={icon} style:font-size="{glyph[size]}px" aria-hidden="true"></i>
		{/if}
	</Tooltip.Trigger>

	<Portal>
		<Tooltip.Positioner>
			<Tooltip.Content>{label}</Tooltip.Content>
		</Tooltip.Positioner>
	</Portal>
</Tooltip.Root>
