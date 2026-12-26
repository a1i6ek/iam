<script lang="ts">
	import type { Snippet } from 'svelte';
	import * as AlertDialog from '#lib/components/shadcn/alert-dialog/index.js';
	import type { IconName } from './icon';
	import Button from './Button.svelte';
	import Input from './Input.svelte';

	type Tone = 'danger' | 'warning' | 'info' | 'neutral';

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
		onConfirm: () => void;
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
		onConfirm,
		children
	}: Props = $props();

	const icons: Record<Tone, IconName> = {
		danger: 'ri-error-warning-line',
		warning: 'ri-alert-line',
		info: 'ri-information-line',
		neutral: 'ri-question-line'
	};

	const badges: Record<Tone, string> = {
		danger: 'bg-destructive/10 text-destructive',
		warning: 'bg-(--color-warning)/10 text-(--color-warning)',
		info: 'bg-(--color-info)/10 text-(--color-info)',
		neutral: 'bg-muted text-foreground'
	};

	let actions = $state<HTMLElement | null>(null);
	let typing = $state<HTMLElement | null>(null);
	let typed = $state('');
	const confirmable = $derived(!confirmText || typed.trim() === confirmText.trim());

	$effect(() => {
		if (open) typed = '';
	});

	function confirm() {
		if (confirmable && !busy) onConfirm();
	}
</script>

<AlertDialog.Root
	{open}
	onOpenChange={(next) => {
		if (!busy || next) open = next;
	}}
>
	<AlertDialog.Content
		class="sm:max-w-md data-[size=default]:sm:max-w-md"
		escapeKeydownBehavior={busy ? 'ignore' : 'close'}
		onOpenAutoFocus={(event) => {
			const target = confirmText
				? typing?.querySelector('input')
				: actions?.querySelector<HTMLElement>('button:last-child');
			if (!target) return;
			event.preventDefault();
			target.focus();
		}}
	>
		<div class="flex items-start gap-3">
			<span
				class={['flex size-9 flex-none items-center justify-center rounded-full', badges[tone]]}
				aria-hidden="true"
			>
				<i class={icon ?? icons[tone]} style:font-size="18px"></i>
			</span>

			<div class="flex min-w-0 flex-1 flex-col gap-1.5">
				<AlertDialog.Title class="text-base font-semibold">{title}</AlertDialog.Title>
				{#if description}
					<AlertDialog.Description class="text-muted-foreground text-sm"
						>{description}</AlertDialog.Description
					>
				{/if}
				{#if children}<div class="mt-1 text-sm">{@render children()}</div>{/if}
				{#if confirmText}
					<form
						class="mt-2 flex flex-col gap-2 text-sm"
						bind:this={typing}
						onsubmit={(event) => {
							event.preventDefault();
							confirm();
						}}
					>
						<p class="m-0">Type <strong>{confirmText}</strong> to confirm.</p>
						<Input
							label="Name"
							bind:value={typed}
							autocomplete="off"
							spellcheck={false}
							disabled={busy}
						/>
					</form>
				{/if}
			</div>
		</div>

		<div class="flex justify-end gap-2" bind:this={actions}>
			<Button variant="outline" disabled={busy} onclick={() => (open = false)}>
				{cancelLabel}
			</Button>
			<Button colorPalette={tone} loading={busy} disabled={busy || !confirmable} onclick={confirm}>
				{confirmLabel}
			</Button>
		</div>
	</AlertDialog.Content>
</AlertDialog.Root>
