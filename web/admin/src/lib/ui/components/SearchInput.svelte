<script lang="ts">
	import type { Size } from '../lib/control';
	import { useLabels } from '../lib/labels';
	import Spinner from './Spinner.svelte';

	type Props = {
		value: string;
		label: string;
		placeholder?: string;
		size?: Exclude<Size, 'lg'>;
		onsubmit?: () => void;
		id?: string;
		name?: string;
		oninput?: (event: Event) => void;
		onkeydown?: (event: KeyboardEvent) => void;
		loading?: boolean;
	};

	let {
		value = $bindable(''),
		label,
		placeholder = label,
		size = 'md',
		onsubmit,
		id,
		name,
		oninput,
		onkeydown,
		loading = false
	}: Props = $props();

	const labels = useLabels();
	const uid = $props.id();

	let input = $state<HTMLInputElement>();

	function clear() {
		if (!input) return;
		input.value = '';
		input.dispatchEvent(new Event('input', { bubbles: true }));
		input.focus();
	}

	function keydown(event: KeyboardEvent) {
		onkeydown?.(event);
		if (event.key === 'Escape' && value !== '' && !event.defaultPrevented) {
			event.preventDefault();
			event.stopPropagation();
			clear();
		}
	}
</script>

{#snippet field()}
	<span class="glyph">
		{#if loading}<Spinner />{:else}<i class="ri-search-line" aria-hidden="true"></i>{/if}
	</span>
	<input
		id={id ?? uid}
		{name}
		type="search"
		{placeholder}
		bind:this={input}
		bind:value
		{oninput}
		onkeydown={keydown}
		aria-label={label}
		aria-busy={loading || undefined}
	/>
	{#if value !== ''}
		<button type="button" class="clear" aria-label={labels.clear} onclick={clear}>
			<i class="ri-close-circle-fill" aria-hidden="true"></i>
		</button>
	{/if}
{/snippet}

{#if onsubmit}
	<form
		class="search"
		data-size={size}
		role="search"
		onsubmit={(event) => {
			event.preventDefault();
			onsubmit();
		}}
	>
		{@render field()}
	</form>
{:else}
	<div class="search" data-size={size}>
		{@render field()}
	</div>
{/if}

<style>
	.search {
		position: relative;
		display: flex;
		flex: 1 1 auto;
		align-items: center;
		min-width: 0;
	}

	.glyph {
		position: absolute;
		left: var(--nudge-9);
		display: flex;
		color: var(--vk-icon-secondary);
		pointer-events: none;
	}

	.glyph i {
		font-size: var(--field-icon-sm);
	}

	input {
		width: 100%;
		min-width: 0;
		height: var(--control-height);
		margin: 0;
		padding: 0 var(--space-6) 0 calc(var(--nudge-9) + var(--field-icon-sm) + var(--space-2));
		border: var(--vk-border-width) solid var(--vk-field-line);
		border-radius: var(--radius-field);
		background: var(--fill-field);
		color: var(--color-text);
		font: var(--font-body-lg);
		outline: none;
		appearance: none;
	}

	.search[data-size='sm'] input {
		height: var(--control-height-sm);
		font: var(--font-body-sm);
	}

	input::placeholder {
		color: var(--color-placeholder);
		opacity: 1;
	}

	input::-webkit-search-cancel-button {
		display: none;
	}

	input:hover {
		border-color: var(--vk-field-line-hover);
	}

	input:focus {
		border-color: var(--vk-stroke-accent);
	}

	.clear {
		position: absolute;
		right: var(--space-1);
		display: grid;
		place-items: center;
		width: 24px;
		height: 24px;
		padding: 0;
		border: 0;
		border-radius: var(--radius-round);
		background: none;
		color: var(--vk-icon-secondary);
		cursor: pointer;
	}

	.clear:hover {
		color: var(--color-text-hint);
	}
</style>
