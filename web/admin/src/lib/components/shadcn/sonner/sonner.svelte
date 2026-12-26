<script lang="ts">
	import { theme } from '#lib/state/theme.svelte.js';
	import { Toaster as Sonner, type ToasterProps as SonnerProps } from 'svelte-sonner';

	let { ...restProps }: SonnerProps = $props();
</script>

<Sonner
	theme={theme.current}
	class="toaster group"
	style="--normal-bg: var(--color-popover); --normal-text: var(--color-popover-foreground); --normal-border: var(--color-border);"
	toastOptions={{
		classes: {
			toast: 'cn-toast'
		}
	}}
	{...restProps}
>
	{#snippet loadingIcon()}
		<i class="ri-loader-4-line text-base animate-spin leading-none" aria-hidden="true"></i>
	{/snippet}
	{#snippet successIcon()}
		<i class="ri-checkbox-circle-line text-base leading-none" aria-hidden="true"></i>
	{/snippet}
	{#snippet errorIcon()}
		<i class="ri-close-circle-line text-base leading-none" aria-hidden="true"></i>
	{/snippet}
	{#snippet infoIcon()}
		<i class="ri-information-line text-base leading-none" aria-hidden="true"></i>
	{/snippet}
	{#snippet warningIcon()}
		<i class="ri-alert-line text-base leading-none" aria-hidden="true"></i>
	{/snippet}
</Sonner>
