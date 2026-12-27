<script lang="ts" generics="Value extends string">
	import type { Snippet } from 'svelte';

	type Props = {
		/** The chosen one of its group: bind the same value to each. */
		group: Value;
		value: Value;
		name: string;
		label: string;
		description?: string;
		disabled?: boolean;
		onchange?: (value: Value) => void;
		children?: Snippet;
	};

	let {
		group = $bindable(),
		value,
		name,
		label,
		description,
		disabled = false,
		onchange,
		children
	}: Props = $props();
</script>

<label class:disabled>
	<input
		type="radio"
		{name}
		{value}
		checked={group === value}
		{disabled}
		onchange={() => {
			group = value;
			onchange?.(value);
		}}
	/>
	<span class="words">
		<span>{label}</span>
		{#if description}<span class="description">{description}</span>{/if}
		{@render children?.()}
	</span>
</label>

<style>
	label {
		display: flex;
		align-items: flex-start;
		gap: var(--space-3);
		font: var(--font-body);
		cursor: pointer;
	}

	input {
		flex: none;
		width: 20px;
		height: 20px;
		margin: 0;
		border: 2px solid var(--vk-line-strong);
		border-radius: var(--radius-round);
		appearance: none;
		cursor: inherit;
		transition: border-color var(--speed);
	}

	label:hover input:enabled {
		background: var(--vk-hover);
	}

	input:checked {
		border: 6px solid var(--vk-accent);
	}

	input:focus-visible {
		outline: var(--vk-border-width-focus) solid var(--vk-focus);
		outline-offset: var(--vk-border-width-focus);
	}

	.disabled {
		opacity: 0.52;
		cursor: not-allowed;
	}

	.words {
		display: flex;
		flex-direction: column;
		min-width: 0;
	}

	.description {
		color: var(--color-text-hint);
		font: var(--font-body-sm);
	}
</style>
