<script lang="ts">
	import type { Snippet } from 'svelte';
	import { enhance, type SubmitFunction } from '$app/forms';
	import { useLabels } from '../lib/labels';
	import Code from './Code.svelte';
	import Dialog from './Dialog.svelte';
	import IconButton from './IconButton.svelte';

	type Props = {
		open?: boolean;
		title: string;
		description?: string;
		meta?: string;
		/** Makes the whole dialog one form, posted to this address. */
		action?: string;
		onsubmit?: SubmitFunction;
		children: Snippet;
		actions?: Snippet;
		status?: Snippet;
	};

	let {
		open = $bindable(false),
		title,
		description,
		meta,
		action,
		onsubmit,
		children,
		actions,
		status
	}: Props = $props();

	const labels = useLabels();
	const uid = $props.id();
</script>

{#snippet sheet()}
	<header>
		<IconButton
			icon="ri-close-line"
			label={labels.close}
			variant="soft"
			rounded
			onclick={() => (open = false)}
		/>

		<h2 id="full-title-{uid}">{title}</h2>
		{#if meta}<span class="meta"><Code tone="quiet" truncate title={meta}>{meta}</Code></span>{/if}
	</header>

	<div class="body" data-ground="page">
		<div class="column">
			{#if description}<p class="description">{description}</p>{/if}
			{@render children()}
		</div>
	</div>

	{#if actions || status}
		<div class="actions">
			{#if status}<span class="status">{@render status()}</span>{/if}
			{@render actions?.()}
		</div>
	{/if}
{/snippet}

<Dialog bind:open kind="full" labelledby="full-title-{uid}">
	{#if action}
		<form class="sheet" method="POST" {action} use:enhance={onsubmit}>{@render sheet()}</form>
	{:else}
		<div class="sheet">{@render sheet()}</div>
	{/if}
</Dialog>

<style>
	.sheet {
		display: grid;
		grid-template-columns: minmax(0, 1fr) auto;
		grid-template-rows: auto minmax(0, 1fr);
		height: 100%;
		min-height: 0;
	}

	header,
	.actions {
		grid-row: 1;
		display: flex;
		align-items: center;
		gap: var(--space-2);
		min-height: var(--bar-height);
		border-bottom: var(--vk-border-width) solid var(--color-border);
	}

	header {
		grid-column: 1;
		gap: var(--space-3);
		min-width: 0;
		padding: var(--space-2) var(--space-3);
	}

	.sheet:not(:has(> .actions)) header {
		grid-column: 1 / -1;
	}

	h2 {
		flex: 0 1 auto;
		min-width: 0;
		overflow: hidden;
		font: var(--font-heading-md);
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.meta {
		display: flex;
		min-width: 0;
	}

	.actions {
		grid-column: 2;
		padding: var(--space-2) var(--space-3) var(--space-2) 0;
	}

	.status {
		color: var(--color-text-hint);
		font: var(--font-body-sm);
	}

	.body {
		grid-row: 2;
		grid-column: 1 / -1;
		overflow-y: auto;
		background: var(--color-body);
		scrollbar-gutter: stable;
		overscroll-behavior: contain;
	}

	.column {
		width: min(var(--dialog-column-width), 100%);
		margin: 0 auto;
		padding: var(--space-5) var(--space-4) var(--space-6);
	}

	.description {
		max-width: 64ch;
		margin-bottom: var(--space-4);
		color: var(--color-text-hint);
	}

	@media (max-width: 40rem) {
		.sheet {
			grid-template-columns: minmax(0, 1fr);
			grid-template-rows: auto minmax(0, 1fr) auto;
		}

		.actions {
			grid-row: 3;
			grid-column: 1;
			flex-wrap: wrap;
			min-height: 0;
			padding: var(--space-2) var(--space-3);
			border-top: var(--vk-border-width) solid var(--color-border);
			border-bottom: 0;
		}

		.actions > :global(.control) {
			flex: 1;
		}

		.status {
			flex-basis: 100%;
			text-align: center;
		}

		.column {
			padding: var(--space-4) var(--space-3) var(--space-5);
		}
	}
</style>
