<script lang="ts">
	import { fly } from 'svelte/transition';
	import type { IconName } from '../lib/icon';
	import { useLabels } from '../lib/labels';
	import { dismiss, pause, resume, toasts, type ToastTone } from '../lib/toast.svelte';

	const labels = useLabels();

	let region = $state<HTMLElement>();

	// In the top layer, and put back over whatever opened since with each new
	// toast: under a dialog's backdrop nobody would see it.
	$effect(() => {
		if (!region?.showPopover) return;
		region.popover = 'manual';
		if (region.matches(':popover-open')) region.hidePopover();
		if (toasts.length > 0) region.showPopover();
	});

	const icons: Record<ToastTone, IconName> = {
		success: 'ri-checkbox-circle-fill',
		danger: 'ri-error-warning-fill'
	};

	const motion =
		typeof window !== 'undefined' && matchMedia('(prefers-reduced-motion: reduce)').matches
			? { y: 0, duration: 120 }
			: { y: 16, duration: 220 };
</script>

<section bind:this={region} class="toaster" aria-live="polite" aria-label={labels.notifications}>
	{#each toasts as toast (toast.id)}
		<div
			class="toast"
			role={toast.tone === 'danger' ? 'alert' : 'status'}
			in:fly={motion}
			out:fly={{ ...motion, y: 8 }}
			onmouseenter={() => pause(toast.id)}
			onmouseleave={() => resume(toast.id)}
			onfocusin={() => pause(toast.id)}
			onfocusout={() => resume(toast.id)}
		>
			<span class="toast-glyph"><i class={icons[toast.tone]} aria-hidden="true"></i></span>
			<p class="toast-message">
				<span class="toast-title">{toast.title}</span>
				{#if toast.description}
					<span class="toast-description">{toast.description}</span>
				{/if}
			</p>
			<button
				type="button"
				class="toast-close"
				aria-label={labels.dismiss}
				onclick={() => dismiss(toast.id)}
			>
				<i class="ri-close-line" aria-hidden="true"></i>
			</button>
		</div>
	{/each}
</section>

<style>
	.toaster {
		position: fixed;
		inset: auto auto var(--space-4) 50%;
		z-index: 100;
		display: flex;
		margin: 0;
		padding: 0;
		overflow: visible;
		border: 0;
		background: none;
		flex-direction: column;
		align-items: center;
		gap: var(--space-2);
		width: min(30rem, calc(100vw - 2 * var(--space-4)));
		transform: translateX(-50%);
		pointer-events: none;
	}

	.toast {
		pointer-events: auto;
	}
</style>
