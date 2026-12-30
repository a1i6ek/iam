<script module lang="ts">
	export type Value = {
		label: string;
		value: string;
		copy: string;
		/** Shown in full only here and now: a secret. */
		secret?: boolean;
	};
</script>

<script lang="ts">
	import { CopyButton } from '#lib/ui/index.js';

	let { values }: { values: Value[] } = $props();
</script>

<dl class="values">
	{#each values as row (row.label + row.value)}
		<div class="row" class:secret={row.secret}>
			<dt>{row.label}</dt>
			<dd>
				<code>{row.value}</code>
				<CopyButton value={row.value} label={row.copy} />
			</dd>
		</div>
	{/each}
</dl>

<style>
	.values {
		display: flex;
		flex-direction: column;
		margin: 0;
		border: var(--vk-border-width) solid var(--color-border);
		border-radius: var(--radius-box);
	}

	.row {
		display: grid;
		grid-template-columns: minmax(7rem, 10rem) minmax(0, 1fr);
		align-items: center;
		gap: var(--space-3);
		padding: var(--space-2) var(--space-3);
	}

	.row + .row {
		border-top: var(--vk-border-width) solid var(--color-border);
	}

	.row.secret {
		background: var(--color-well);
	}

	dt {
		font: var(--font-heading-sm);
		color: var(--color-text-hint);
	}

	dd {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-2);
		min-width: 0;
		margin: 0;
	}

	code {
		font: var(--font-body);
		overflow-wrap: anywhere;
		font-family: var(--font-family-mono);
	}

	@media (max-width: 36rem) {
		.row {
			grid-template-columns: 1fr;
			gap: var(--nudge-2);
		}
	}
</style>
