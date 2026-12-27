<script lang="ts">
	type Props = {
		offered: string[];
		chosen: string[];
		extra: string;
		param: string;
		onenter: () => void;
	};

	let { offered, chosen = $bindable([]), extra = $bindable(''), param, onenter }: Props = $props();

	function toggle(scope: string) {
		chosen = chosen.includes(scope) ? chosen.filter((it) => it !== scope) : [...chosen, scope];
	}
</script>

<div class="field">
	<span class="label">Scopes</span>
	{#if offered.length > 0}
		<div class="chips">
			{#each offered as scope (scope)}
				<button
					type="button"
					class:on={chosen.includes(scope)}
					aria-pressed={chosen.includes(scope)}
					onclick={() => toggle(scope)}
				>
					{#if chosen.includes(scope)}
						<i class="ri-check-line" style:font-size="13px" aria-hidden="true"></i>
					{/if}
					{scope}
				</button>
			{/each}
		</div>
	{/if}
	<input
		id="token-preview-extra-scopes"
		name="token-preview-extra-scopes"
		class="extra"
		bind:value={extra}
		placeholder="Other scopes, separated by spaces"
		onkeydown={(event) => {
			if (event.key === 'Enter') {
				event.preventDefault();
				onenter();
			}
		}}
		aria-label="Other scopes"
		autocapitalize="none"
		spellcheck="false"
	/>
	<code class="param">scope={param || '(none)'}</code>
</div>

<style>
	.field {
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
	}

	.label {
		font: var(--font-heading-sm);
	}

	.chips {
		display: flex;
		flex-wrap: wrap;
		gap: var(--nudge-6);
	}

	.chips button {
		font: var(--font-body-sm);
		display: inline-flex;
		align-items: center;
		gap: var(--nudge-4);
		height: 28px;
		padding: 0 var(--space-2);
		border: var(--vk-border-width) solid var(--color-border);
		border-radius: var(--radius-lg);
		background: transparent;
		color: var(--color-text-hint);
		font-family: var(--font-family-mono);
		cursor: pointer;
	}

	.chips button.on {
		border-color: var(--color-text);
		background: var(--color-text);
		color: var(--color-surface);
	}

	.extra {
		font: var(--font-body);
		height: 36px;
		padding: 0 var(--nudge-12);
		border: none;
		border-radius: var(--radius-control-sm);
		background: var(--fill-field);
		color: var(--color-text);
		font-family: var(--font-family-mono);
	}

	.extra:hover:not(:focus) {
		background: var(--fill-field-hover);
	}

	.extra:focus {
		outline: none;
		background: var(--color-surface);
		box-shadow: inset 0 0 0 var(--nudge-2) var(--color-brand);
	}

	.param {
		font: var(--font-caption);
		overflow-wrap: anywhere;
		color: var(--color-text-hint);
		font-family: var(--font-family-mono);
	}
</style>
