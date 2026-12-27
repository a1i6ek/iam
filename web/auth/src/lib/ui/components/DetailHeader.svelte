<script lang="ts">
	import type { Snippet } from 'svelte';
	import Breadcrumbs, { type Crumb } from './Breadcrumbs.svelte';
	import Code from './Code.svelte';
	import CopyButton from './CopyButton.svelte';

	type Props = {
		trail: Crumb[];
		title: string;
		mark: Snippet;
		tags?: Snippet;
		identifier: { value: string; label: string };
		description?: string;
		actions?: Snippet;
	};

	let { trail, title, mark, tags, identifier, description, actions }: Props = $props();
</script>

<header>
	<Breadcrumbs {trail} />

	<div class="row">
		<div class="who">
			{@render mark()}
			<div class="words">
				<div class="line">
					<h1>{title}</h1>
					{@render tags?.()}
				</div>
				<div class="line about">
					<span class="identifier">
						<Code tone="quiet" truncate title={identifier.label}>{identifier.value}</Code>
						<CopyButton value={identifier.value} label={identifier.label} />
					</span>
					{#if description}<span class="description" title={description}>{description}</span>{/if}
				</div>
			</div>
		</div>
		{#if actions}<div class="line">{@render actions()}</div>{/if}
	</div>
</header>

<style>
	header {
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
	}

	.row {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-3) var(--space-4);
	}

	.who {
		display: flex;
		align-items: center;
		gap: var(--space-3);
		min-width: 0;
	}

	.words {
		display: flex;
		flex-direction: column;
		gap: var(--nudge-2);
		min-width: 0;
	}

	.line {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--nudge-2) var(--space-2);
		min-width: 0;
	}

	h1 {
		font: var(--font-heading-xl);
		letter-spacing: -0.01em;
		overflow-wrap: anywhere;
	}

	.about {
		color: var(--color-text-hint);
		font: var(--font-body-sm);
	}

	.identifier {
		display: inline-flex;
		align-items: center;
		gap: var(--nudge-2);
		min-width: 0;
	}

	.description {
		overflow: hidden;
		min-width: 0;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
</style>
