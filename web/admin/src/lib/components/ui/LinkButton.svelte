<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { HTMLAnchorAttributes } from 'svelte/elements';
	import { controlClass, type ControlProps } from './control';

	type Props = HTMLAnchorAttributes &
		Omit<ControlProps, 'loading'> & {
			href: string;
			block?: boolean;
			children: Snippet;
		};

	let {
		href,
		size,
		variant = 'solid',
		colorPalette = 'neutral',
		disabled = false,
		block = false,
		icon,
		class: className,
		children,
		...rest
	}: Props = $props();
</script>

<!-- eslint-disable svelte/no-navigation-without-resolve -->
<a
	href={disabled ? undefined : href}
	class={[
		controlClass({ variant, colorPalette, size: size ?? (block ? 'lg' : 'md'), block }),
		disabled && 'pointer-events-none opacity-50',
		className
	]}
	aria-disabled={disabled || undefined}
	role={disabled ? 'link' : undefined}
	{...rest}
>
	{#if icon}
		<i class={icon} aria-hidden="true"></i>
	{/if}

	{@render children()}
</a>
