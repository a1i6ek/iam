<script lang="ts">
	import type { Snippet } from 'svelte';

	type Props = {
		/** Shown while true; closing it sets it false. */
		open?: boolean;
		/** page: centred, a sheet from the bottom on a phone. alert: a question.
		    drawer: a side panel. full: nearly the whole window. search: near the
		    top, growing down as it fills; the whole window on a phone. */
		kind?: 'page' | 'alert' | 'drawer' | 'full' | 'search';
		side?: 'left' | 'right';
		size?: 's' | 'm' | 'l';
		/** Busy: nothing closes it but the code that opened it. */
		locked?: boolean;
		/** Keeps what is inside while it is closed, instead of starting afresh. */
		keep?: boolean;
		labelledby?: string;
		describedby?: string;
		label?: string;
		/** A selector for what takes the focus; the page itself otherwise. */
		focus?: string;
		onclose?: () => void;
		children: Snippet;
	};

	let {
		open = $bindable(false),
		kind = 'page',
		side = 'right',
		size = 's',
		locked = false,
		keep = false,
		labelledby,
		describedby,
		label,
		focus,
		onclose,
		children
	}: Props = $props();

	/** As long as --leave below. */
	const LEAVE_MS = 200;

	let dialog = $state<HTMLDialogElement>();
	let frame = $state<HTMLDivElement>();
	let closing = $state(false);
	let timer: ReturnType<typeof setTimeout> | undefined;

	$effect(() => {
		if (!dialog) return;

		if (open) {
			clearTimeout(timer);
			closing = false;
			if (dialog.open) return;

			// The page behind stays still, and as wide as its scrollbar left it.
			const page = document.documentElement;
			page.style.scrollbarGutter = innerWidth > page.clientWidth ? 'stable' : '';
			dialog.showModal();
			// The page itself takes focus, as VKUI's does, not its first button:
			// nothing is ringed before the reader moves.
			const target = focus ? frame?.querySelector<HTMLElement>(focus) : undefined;
			(target ?? frame)?.focus({ preventScroll: true });
		} else if (dialog.open) {
			leave();
		}
	});

	$effect(() => () => {
		clearTimeout(timer);
		release();
	});

	/** The page has its own scrollbar back once no other dialog is up. */
	function release() {
		const others = [...document.querySelectorAll('dialog[open]')].some((each) => each !== dialog);
		if (!others) document.documentElement.style.scrollbarGutter = '';
	}

	function leave() {
		if (matchMedia('(prefers-reduced-motion: reduce)').matches) {
			dialog?.close();
			return;
		}

		closing = true;
		clearTimeout(timer);
		timer = setTimeout(() => {
			closing = false;
			dialog?.close();
		}, LEAVE_MS);
	}

	function dismiss() {
		if (!locked) open = false;
	}

	function closed() {
		open = false;
		release();
		onclose?.();
	}

	// Pressed and let go on the backdrop: a drag that began in a field and ended
	// outside, selecting its text, closes nothing.
	let pressed = false;
	const outside = $derived(kind === 'page' || kind === 'drawer' || kind === 'search');
</script>

<dialog
	bind:this={dialog}
	class="dialog"
	data-kind={kind}
	data-side={side}
	data-size={size}
	data-closing={closing || undefined}
	role={kind === 'alert' ? 'alertdialog' : undefined}
	aria-labelledby={labelledby}
	aria-describedby={describedby}
	aria-label={label}
	oncancel={(event) => {
		event.preventDefault();
		dismiss();
	}}
	onclose={(event) => event.target === dialog && closed()}
	onpointerdown={(event) => (pressed = event.target === dialog)}
	onclick={(event) => outside && pressed && event.target === dialog && dismiss()}
>
	<div class="frame" data-ground="card" bind:this={frame} tabindex="-1">
		{#if keep || open || closing}{@render children()}{/if}
	</div>
</dialog>

<style>
	/* It arrives quickly and settles, and leaves faster than it came. These are
	   transitions, not animations: closed halfway in, it turns back from where
	   it is. --away is where it comes from and goes to. */
	.dialog {
		--enter: 320ms;
		--leave: 200ms;
		--away: translateY(var(--space-3)) scale(0.97);
		--faded: 0;

		width: min(100% - 2 * var(--space-4), 430px);
		max-width: none;
		max-height: none;
		margin: auto;
		padding: 0;
		overflow: visible;
		border: 0;
		background: transparent;
		color: var(--color-text);
	}

	.dialog::backdrop {
		background: var(--vk-modal-backdrop);
		transition: opacity 240ms var(--ease-enter);
	}

	.frame {
		display: flex;
		flex-direction: column;
		max-height: min(640px, 100dvh - 2 * var(--space-6));
		overflow: hidden;
		border-radius: var(--radius-surface);
		background: var(--vk-card-overlay);
		box-shadow: var(--vk-shadow-dialog);
		outline: none;
		transition:
			opacity 180ms linear,
			transform var(--enter) var(--ease-enter);
	}

	.dialog[data-size='m'] {
		width: min(100% - 2 * var(--space-4), 680px);
	}

	.dialog[data-size='l'] {
		width: min(100% - 2 * var(--space-4), 880px);
	}

	.dialog[data-kind='alert'] {
		--enter: 260ms;
		--away: scale(0.94);

		width: min(100% - 2 * var(--space-5), 416px);
	}

	.dialog[data-kind='drawer'] {
		--enter: 380ms;
		--gap: var(--space-3);
		--away: translateX(calc(100% + var(--gap)));
		--faded: 1;

		width: min(100% - 2 * var(--gap), 32rem);
		height: calc(100dvh - 2 * var(--gap));
		margin: var(--gap) var(--gap) var(--gap) auto;
	}

	.dialog[data-kind='drawer'][data-side='left'] {
		--gap: 0px;
		--away: translateX(-100%);

		width: min(100% - var(--space-7), 18rem);
		margin: 0 auto 0 0;
	}

	.dialog[data-kind='drawer'] .frame {
		height: 100%;
		max-height: none;
	}

	.dialog[data-kind='drawer'][data-side='left'] .frame {
		border-radius: 0;
	}

	.dialog[data-kind='full'] {
		--enter: 360ms;
		--away: translateY(var(--space-5)) scale(0.985);

		width: calc(100% - 2 * var(--space-3));
		height: calc(100dvh - 2 * var(--space-3));
	}

	.dialog[data-kind='full'] .frame {
		height: 100%;
		max-height: none;
	}

	.dialog[data-kind='search'] {
		--enter: 240ms;
		--top: 12dvh;
		--away: translateY(calc(-1 * var(--space-2))) scale(0.98);

		width: min(100% - 2 * var(--space-4), 600px);
		margin: var(--top) auto auto;
	}

	.dialog[data-kind='search'] .frame {
		max-height: min(520px, 100dvh - var(--top) - var(--space-5));
	}

	@media (max-width: 47.99rem) {
		.dialog[data-kind='page'] {
			--enter: 420ms;
			--away: translateY(100%);
			--faded: 1;

			width: 100%;
			max-width: 430px;
			margin: auto auto 0;
		}

		.dialog[data-kind='page'] .frame {
			max-height: calc(100dvh - var(--space-7));
			padding-bottom: env(safe-area-inset-bottom);
			border-radius: var(--radius-surface) var(--radius-surface) 0 0;
		}

		.dialog[data-kind='drawer'][data-side='right'] {
			--gap: 0px;

			width: 100%;
		}

		.dialog[data-kind='full'] {
			--away: translateY(var(--space-6));

			width: 100%;
			height: 100dvh;
		}

		.dialog[data-kind='search'] {
			--top: 0px;

			width: 100%;
			height: 100dvh;
		}

		.dialog[data-kind='search'] .frame {
			height: 100%;
			max-height: none;
			padding: env(safe-area-inset-top) 0 env(safe-area-inset-bottom);
		}

		.dialog:is([data-kind='full'], [data-kind='drawer'], [data-kind='search']) .frame {
			border-radius: 0;
		}
	}

	.dialog[data-closing] .frame {
		opacity: var(--faded);
		transform: var(--away);
		transition:
			opacity 140ms linear,
			transform var(--leave) var(--ease-leave);
	}

	.dialog[data-closing]::backdrop {
		opacity: 0;
		transition: opacity var(--leave) linear;
	}

	@starting-style {
		.dialog[open] .frame {
			opacity: var(--faded);
			transform: var(--away);
		}

		.dialog[open]::backdrop {
			opacity: 0;
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.dialog .frame,
		.dialog::backdrop {
			transition: none;
		}
	}
</style>
