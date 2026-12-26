<script lang="ts">
	import { cn } from '#lib/utils.js';
	import type { IconName } from './icon';
	import { controlClass, type ControlProps, type Size } from './control';
	import Spinner from './Spinner.svelte';
	import Tooltip from './Tooltip.svelte';

	type Props = Omit<ControlProps, 'icon'> & {
		icon: IconName;
		label: string;
		placement?: 'top' | 'bottom' | 'left' | 'right';
		expanded?: boolean;
		controls?: string;
		class?: string;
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
		class: className,
		onclick
	}: Props = $props();

	const glyph: Record<Size, number> = { sm: 16, md: 18, lg: 20 };
</script>

<Tooltip {label} {placement}>
	{#snippet children(trigger)}
		<button
			{...trigger()}
			type="button"
			class={cn(controlClass({ variant, colorPalette, size, iconOnly: true }), className)}
			data-icon="true"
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
		</button>
	{/snippet}
</Tooltip>
