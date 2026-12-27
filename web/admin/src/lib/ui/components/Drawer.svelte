<script lang="ts">
	import type { Snippet } from 'svelte';
	import { useLabels } from '../lib/labels';
	import Dialog from './Dialog.svelte';
	import IconButton from './IconButton.svelte';

	type Props = {
		open?: boolean;
		title: string;
		subtitle?: string;
		children: Snippet;
		actions?: Snippet;
		onclose?: () => void;
	};

	let { open = $bindable(false), title, subtitle, children, actions, onclose }: Props = $props();

	const labels = useLabels();
	const uid = $props.id();
</script>

<Dialog bind:open kind="drawer" labelledby="drawer-title-{uid}" {onclose}>
	<header>
		<div class="heading">
			<h2 id="drawer-title-{uid}">{title}</h2>
			{#if subtitle}<p>{subtitle}</p>{/if}
		</div>
		<IconButton
			icon="ri-close-line"
			label={labels.close}
			variant="soft"
			rounded
			onclick={() => (open = false)}
		/>
	</header>

	<div class="content">{@render children()}</div>

	{#if actions}<footer>{@render actions()}</footer>{/if}
</Dialog>

<style>
	header {
		display: flex;
		flex: none;
		align-items: center;
		gap: var(--space-3);
		min-height: var(--bar-height);
		padding: var(--space-3) var(--space-3) var(--space-3) var(--space-5);
		border-bottom: var(--vk-border-width) solid var(--color-border);
	}

	.heading {
		flex: 1;
		min-width: 0;
	}

	h2 {
		font: var(--font-heading-md);
		overflow-wrap: anywhere;
	}

	p {
		margin-top: var(--nudge-2);
		color: var(--color-text-hint);
		font: var(--font-body-sm);
	}

	.content {
		flex: 1;
		min-height: 0;
		overflow-y: auto;
		padding: var(--space-5);
		overscroll-behavior: contain;
	}

	footer {
		display: flex;
		flex: none;
		justify-content: flex-end;
		gap: var(--space-2);
		padding: var(--space-3) var(--space-5);
		border-top: var(--vk-border-width) solid var(--color-border);
	}

	@media (max-width: 30rem) {
		.content {
			padding: var(--space-4);
		}

		footer {
			flex-direction: column;
			padding: var(--space-3) var(--space-4);
		}
	}
</style>
