<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { Attachment } from 'svelte/attachments';
	import { anchored, type Side } from '../lib/anchor';

	type Props = {
		label: string;
		placement?: Side;
		disabled?: boolean;
		/** The one element it speaks of. */
		children: Snippet;
	};

	let { label, placement = 'bottom', disabled = false, children }: Props = $props();

	const DELAY_MS = 300;

	const uid = $props.id();
	const id = `tooltip-${uid}`;

	let target = $state<HTMLElement | null>(null);
	let shown = $state(false);

	const watch: Attachment<HTMLElement> = (holder) => {
		target = holder.firstElementChild as HTMLElement | null;
		let timer: ReturnType<typeof setTimeout> | undefined;

		const hide = () => {
			clearTimeout(timer);
			shown = false;
		};
		const listeners: [string, (event: Event) => void][] = [
			[
				'pointerover',
				(event) => {
					if ((event as PointerEvent).pointerType !== 'mouse' || shown) return;
					clearTimeout(timer);
					timer = setTimeout(() => (shown = true), DELAY_MS);
				}
			],
			[
				'pointerout',
				(event) => {
					if (!holder.contains((event as PointerEvent).relatedTarget as Node | null)) hide();
				}
			],
			['pointerdown', hide],
			['focusin', (event) => (shown = (event.target as Element).matches(':focus-visible'))],
			['focusout', hide],
			['keydown', (event) => (event as KeyboardEvent).key === 'Escape' && hide()]
		];
		for (const [type, listener] of listeners) holder.addEventListener(type, listener);

		return () => {
			clearTimeout(timer);
			for (const [type, listener] of listeners) holder.removeEventListener(type, listener);
		};
	};

	// Read out only where it adds to the name: an icon button is named by it.
	$effect(() => {
		if (!target || disabled || target.getAttribute('aria-label') === label) return;
		const described = target;
		described.setAttribute('aria-describedby', id);
		return () => described.removeAttribute('aria-describedby');
	});
</script>

<span class="holder" {@attach watch}>
	{@render children()}
	{#if !disabled}
		<span class="words" {id} hidden>{label}</span>
		{#if shown}
			<span
				class="tooltip"
				role="tooltip"
				aria-hidden="true"
				{@attach anchored(() => target, { side: placement, align: 'center', gap: 6 })}>{label}</span
			>
		{/if}
	{/if}
</span>

<style>
	.holder {
		display: contents;
	}

	.words {
		display: none;
	}

	.tooltip {
		position: fixed;
		inset: auto;
		z-index: 40;
		max-width: 16rem;
		margin: 0;
		padding: var(--nudge-6) var(--space-2);
		border: 0;
		border-radius: var(--radius-md);
		background: var(--vk-inverse);
		color: var(--vk-on-inverse);
		font: var(--font-caption);
		text-align: center;
		white-space: normal;
		overflow-wrap: anywhere;
		pointer-events: none;
		animation: show var(--speed) ease-out;
	}

	@keyframes show {
		from {
			opacity: 0;
		}
	}
</style>
