<script lang="ts">
	import type { TokenPreview } from '#lib/api/index.js';
	import { CodeBlock } from '#lib/components/common/index.js';

	type Props = { preview: TokenPreview };

	let { preview }: Props = $props();

	const granted = $derived(preview.decisions.filter((it) => it.granted).length);

	const blocks = $derived(
		[
			{ title: 'Access token header', value: preview.access_token_header },
			{ title: 'Access token claims', value: preview.access_token },
			{ title: 'ID token claims', value: preview.id_token }
		].filter((block) => block.value)
	);
</script>

<div class="result">
	<div class="verdict" class:issued={preview.issued}>
		<i
			class={preview.issued ? 'ri-check-line' : 'ri-close-line'}
			style:font-size="18px"
			aria-hidden="true"
		></i>
		<div>
			<strong>{preview.issued ? 'A token would be issued' : 'No token would be issued'}</strong>
			{#if preview.reason}
				<p>{preview.reason}</p>
			{:else if preview.issued}
				<p>
					{granted} of {preview.decisions.length}
					requested {preview.decisions.length === 1 ? 'scope' : 'scopes'} granted.
				</p>
			{/if}
		</div>
	</div>

	{#if preview.decisions.length > 0}
		<ul class="decisions">
			{#each preview.decisions as decision (decision.scope)}
				<li class:granted={decision.granted}>
					<i
						class={decision.granted ? 'ri-check-line' : 'ri-close-line'}
						style:font-size="15px"
						aria-hidden="true"
					></i>
					<code>{decision.scope}</code>
					<span class="kind">
						{decision.is_default ? 'Default' : decision.kind === 'api' ? 'API' : 'OpenID'}
					</span>
					<span class="reason">{decision.reason}</span>
				</li>
			{/each}
		</ul>
	{/if}

	{#each blocks as block (block.title)}
		<CodeBlock title={block.title} code={JSON.stringify(block.value, null, 2)} />
	{/each}
</div>

<style>
	.result {
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
		margin-top: var(--space-4);
	}

	.verdict {
		display: flex;
		align-items: flex-start;
		gap: var(--space-2);
		padding: var(--space-3);
		border-radius: var(--radius-box);
		background: var(--vk-danger-soft);
		color: var(--color-danger);
	}

	.verdict.issued {
		background: var(--vk-success-soft);
		color: var(--color-success);
	}

	.verdict strong {
		color: var(--color-text);
	}

	.verdict p {
		font: var(--font-body-sm);
		margin: var(--nudge-2) 0 0;
		color: var(--color-text-hint);
	}

	.decisions {
		margin: 0;
		padding: 0;
		overflow: hidden;
		border: var(--vk-border-width) solid var(--color-border);
		border-radius: var(--radius-box);
		list-style: none;
	}

	.decisions li {
		display: grid;
		grid-template-columns: auto minmax(8rem, auto) auto 1fr;
		align-items: center;
		gap: var(--space-2);
		padding: var(--space-2) var(--space-3);
		color: var(--color-danger);
	}

	.decisions li.granted {
		color: var(--color-success);
	}

	.decisions li + li {
		border-top: var(--vk-border-width) solid var(--color-border);
	}

	.decisions code {
		font: var(--font-heading-sm);
		color: var(--color-text);
		font-family: var(--font-family-mono);
	}

	.kind {
		font: var(--font-caption);
		padding: var(--vk-border-width) var(--nudge-6);
		border-radius: var(--radius-round);
		background: var(--color-secondary-alt);
		color: var(--color-text-hint);
	}

	.reason {
		font: var(--font-body-sm);
		color: var(--color-text-hint);
	}

	@media (max-width: 34rem) {
		.decisions li {
			grid-template-columns: auto 1fr auto;
		}

		.reason {
			grid-column: 2 / -1;
		}
	}
</style>
