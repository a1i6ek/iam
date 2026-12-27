<script lang="ts">
	import type { Snippet } from 'svelte';

	type Props = {
		checked: boolean | 'indeterminate';
		onchange?: (checked: boolean) => void;
		disabled?: boolean;
		id?: string;
		name?: string;
		/** Its words: a string, or children where they hold a link. */
		label?: string;
		/** Names a box that stands with no words beside it. */
		title?: string;
		children?: Snippet;
	};

	let {
		checked = $bindable(false),
		onchange,
		disabled = false,
		id,
		name,
		label,
		title,
		children
	}: Props = $props();

	const uid = $props.id();
	const state = $derived(
		checked === 'indeterminate' ? 'indeterminate' : checked ? 'checked' : 'unchecked'
	);
</script>

<label data-scope="checkbox" data-part="root" data-disabled={disabled || undefined}>
	<input
		id={id ?? `checkbox-${uid}`}
		{name}
		type="checkbox"
		bind:checked={
			() => checked === true,
			(next) => {
				checked = next;
				onchange?.(next);
			}
		}
		indeterminate={checked === 'indeterminate'}
		aria-label={label || children ? undefined : title}
		{title}
		{disabled}
	/>
	<span data-scope="checkbox" data-part="control" data-state={state} aria-hidden="true">
		{#if checked}
			<i class={checked === true ? 'ri-check-line' : 'ri-subtract-line'} style:font-size="14px"></i>
		{/if}
	</span>
	{#if children || label}
		<span data-scope="checkbox" data-part="label"
			>{#if children}{@render children()}{:else}{label}{/if}</span
		>
	{/if}
</label>

<style>
	label[data-part='root'] {
		align-items: flex-start;
	}

	label > [data-part='control'] {
		flex-shrink: 0;
	}

	/* Over the box, so a click with a key held reaches it as it is. */
	input {
		position: absolute;
		top: 0;
		left: 0;
		width: 20px;
		height: 20px;
		margin: 0;
		opacity: 0;
		cursor: inherit;
	}

	[data-part='label'] :global(a) {
		font-weight: var(--font-weight-semibold);
	}
</style>
