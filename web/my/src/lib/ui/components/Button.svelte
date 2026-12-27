<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { HTMLAnchorAttributes, HTMLButtonAttributes } from 'svelte/elements';
	import type { ControlProps } from '../lib/control';
	import type { IconName } from '../lib/icon';
	import Spinner from './Spinner.svelte';

	type Props = Omit<HTMLButtonAttributes, 'disabled'> &
		ControlProps & {
			iconAfter?: IconName;
			/** Spans its container, one size up: a form's own buttons stand as
			    tall as its fields. */
			block?: boolean;
			/** Its words. Without them it is a square around its icon: use
			    IconButton, which names it. */
			children?: Snippet;
		};

	let {
		size,
		variant = 'solid',
		colorPalette = 'neutral',
		loading = false,
		disabled = false,
		rounded = false,
		pressed,
		href,
		target,
		rel,
		download,
		icon,
		iconAfter,
		block = false,
		type = 'button',
		class: className,
		children,
		...rest
	}: Props = $props();

	const look = $derived({
		class: ['control', className],
		'data-size': size ?? (block ? 'lg' : 'md'),
		'data-variant': variant,
		'data-palette': colorPalette,
		'data-icon': children ? undefined : '',
		'data-rounded': rounded ? '' : undefined,
		'data-block': block ? '' : undefined,
		'data-loading': loading ? '' : undefined,
		'aria-busy': loading || undefined
	});
	const off = $derived(disabled || loading);
</script>

{#snippet inside()}
	{#if icon}<i class="{icon} control-before" aria-hidden="true"></i>{/if}
	{#if children}<span class="control-words">{@render children()}</span>{/if}
	{#if iconAfter}<i class="{iconAfter} control-after" aria-hidden="true"></i>{/if}
	{#if loading}<span class="control-busy"><Spinner /></span>{/if}
{/snippet}

{#if href !== undefined}
	<!-- eslint-disable svelte/no-navigation-without-resolve -->
	<a
		{...rest as HTMLAnchorAttributes}
		{...look}
		href={off ? undefined : href}
		{target}
		{rel}
		{download}
		role={off ? 'link' : undefined}
		aria-disabled={off || undefined}
	>
		{@render inside()}
	</a>
{:else}
	<button {...rest} {...look} {type} aria-pressed={pressed} disabled={off}>
		{@render inside()}
	</button>
{/if}
