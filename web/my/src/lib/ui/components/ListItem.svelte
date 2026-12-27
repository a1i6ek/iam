<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { IconName } from '../lib/icon';
	import Thumb from './Thumb.svelte';

	type Props = {
		icon?: IconName;
		/** What stands before the words, in the icon's place. */
		lead?: Snippet;
		title?: string | Snippet;
		description?: string;
		end?: Snippet;
		below?: Snippet;
		children?: Snippet;
		/** Makes the whole row a link. */
		href?: string;
	};

	let { icon, lead, title, description, end, below, children, href }: Props = $props();
</script>

{#snippet row()}
	{#if lead}
		<span class="lead">{@render lead()}</span>
	{:else if icon}
		<Thumb {icon} />
	{/if}
	<span class="words">
		{#if typeof title === 'string'}
			<strong>{title}</strong>
		{:else if title}
			<strong>{@render title()}</strong>
		{/if}
		{#if description}<span class="description">{description}</span>{/if}
		{@render children?.()}
	</span>
	{#if end}<span class="end">{@render end()}</span>{/if}
	{#if href}<i class="ri-arrow-right-s-line chevron" aria-hidden="true"></i>{/if}
{/snippet}

<li>
	{#if href}
		<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- the caller resolves it -->
		<a class="row" {href}>{@render row()}</a>
	{:else}
		<div class="row">{@render row()}</div>
	{/if}
	{#if below}<div class="below" class:inset={icon}>{@render below()}</div>{/if}
</li>

<style>
	li {
		min-width: 0;
	}

	.row {
		display: flex;
		align-items: center;
		gap: var(--space-3);
		padding: var(--row-pad);
	}

	li:has(.below) .row {
		padding-bottom: 0;
	}

	a {
		color: inherit;
		text-decoration: none;
		transition: background-color var(--speed-fast);
	}

	a:hover {
		background: var(--vk-hover);
		text-decoration: none;
	}

	a:focus-visible {
		outline-offset: -2px;
	}

	.lead,
	.end {
		display: inline-flex;
		flex: none;
		align-items: center;
		gap: var(--space-2);
	}

	.words {
		display: flex;
		flex: 1;
		flex-direction: column;
		min-width: 0;
		overflow-wrap: anywhere;
	}

	strong {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2);
	}

	.description {
		color: var(--color-text-hint);
		font: var(--font-body-sm);
	}

	.chevron {
		color: var(--vk-icon-secondary);
		font-size: var(--field-icon-sm);
	}

	.below {
		padding: var(--row-pad);
		padding-top: var(--space-3);
	}

	.below.inset {
		padding-left: calc(var(--space-7) + var(--space-3));
	}

	@media (max-width: 30rem) {
		.below.inset {
			padding-left: 0;
		}
	}
</style>
