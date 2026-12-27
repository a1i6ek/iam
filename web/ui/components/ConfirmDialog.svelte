<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { ColorPalette } from '../lib/control';
	import type { IconName } from '../lib/icon';
	import Button from './Button.svelte';
	import Dialog from './Dialog.svelte';
	import TextField from './TextField.svelte';

	type Tone = Exclude<ColorPalette, 'success'>;

	type Props = {
		open?: boolean;
		title: string;
		description?: string;
		tone?: Tone;
		icon?: IconName;
		confirmLabel: string;
		cancelLabel?: string;
		busy?: boolean;
		/** What has to be typed before it can be confirmed: the name of what
		    is deleted. Clicking through a dialog is a habit; typing a name is
		    not. */
		confirmText?: string;
		onconfirm: () => void;
		children?: Snippet;
	};

	let {
		open = $bindable(false),
		title,
		description,
		tone = 'danger',
		icon,
		confirmLabel,
		cancelLabel = 'Cancel',
		busy = false,
		confirmText,
		onconfirm,
		children
	}: Props = $props();

	const icons: Record<Tone, IconName> = {
		danger: 'ri-error-warning-line',
		warning: 'ri-alert-line',
		info: 'ri-information-line',
		neutral: 'ri-question-line'
	};

	const uid = $props.id();

	let typed = $state('');
	const confirmable = $derived(!confirmText || typed.trim() === confirmText.trim());

	$effect(() => {
		if (open) typed = '';
	});

	function confirm() {
		if (confirmable && !busy) onconfirm();
	}
</script>

<Dialog
	bind:open
	kind="alert"
	locked={busy}
	labelledby="confirm-title-{uid}"
	describedby={description ? `confirm-text-${uid}` : undefined}
	focus={confirmText ? 'input' : '[data-confirm]'}
>
	<div class="content">
		<span class="mark {tone}" aria-hidden="true"><i class={icon ?? icons[tone]}></i></span>

		<div class="words">
			<h2 id="confirm-title-{uid}">{title}</h2>
			{#if description}<p id="confirm-text-{uid}">{description}</p>{/if}
			{#if children}<div class="extra">{@render children()}</div>{/if}

			{#if confirmText}
				<form
					onsubmit={(event) => {
						event.preventDefault();
						confirm();
					}}
				>
					<p>Type <strong>{confirmText}</strong> to confirm.</p>
					<TextField
						label="Name"
						look="none"
						placeholder={confirmText}
						bind:value={typed}
						autocomplete="off"
						spellcheck={false}
						disabled={busy}
					/>
				</form>
			{/if}
		</div>
	</div>

	<div class="actions">
		<Button variant="outline" disabled={busy} onclick={() => (open = false)}>{cancelLabel}</Button>
		<Button
			colorPalette={tone}
			loading={busy}
			disabled={busy || !confirmable}
			onclick={confirm}
			data-confirm
		>
			{confirmLabel}
		</Button>
	</div>
</Dialog>

<style>
	.content {
		display: flex;
		gap: var(--space-3);
		padding: var(--space-5) var(--space-5) var(--space-4);
		overflow-y: auto;
	}

	.mark {
		display: grid;
		flex: none;
		place-items: center;
		width: 40px;
		height: 40px;
		border-radius: var(--radius-round);
		background: var(--vk-neutral);
		color: var(--color-text-hint);
		font-size: var(--icon-lg);
	}

	.mark i {
		font-size: inherit;
	}

	.danger {
		background: var(--vk-danger-soft);
		color: var(--vk-danger-text);
	}

	.warning {
		background: var(--vk-warning-soft);
		color: var(--vk-warning-text);
	}

	.info {
		background: var(--vk-info-soft);
		color: var(--vk-info-text);
	}

	.words {
		display: flex;
		flex: 1;
		flex-direction: column;
		gap: var(--space-2);
		min-width: 0;
		overflow-wrap: anywhere;
	}

	h2 {
		font: var(--font-heading-md);
	}

	p,
	.extra {
		color: var(--color-text-hint);
		font: var(--font-body);
	}

	form {
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
		margin-top: var(--space-1);
	}

	strong {
		color: var(--color-text);
	}

	.actions {
		display: flex;
		flex: none;
		justify-content: flex-end;
		gap: var(--space-2);
		padding: 0 var(--space-4) var(--space-4);
	}

	@media (max-width: 30rem) {
		.actions > :global(.control) {
			flex: 1;
		}
	}
</style>
