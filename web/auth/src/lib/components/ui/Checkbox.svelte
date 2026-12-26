<script lang="ts">
	import type { Snippet } from 'svelte';

	type Props = {
		checked: boolean;
		disabled?: boolean;
		id?: string;
		name?: string;
		children: Snippet;
	};

	let { checked = $bindable(false), disabled = false, id, name, children }: Props = $props();

	const uid = $props.id();
	const state = $derived(checked ? 'checked' : 'unchecked');
</script>

<label data-scope="checkbox" data-part="root" data-disabled={disabled || undefined}>
	<input id={id ?? `checkbox-${uid}`} {name} type="checkbox" bind:checked {disabled} />
	<span data-scope="checkbox" data-part="control" data-state={state} aria-hidden="true">
		{#if checked}
			<i class="ri-check-line" style:font-size="14px"></i>
		{/if}
	</span>
	<span data-scope="checkbox" data-part="label">{@render children()}</span>
</label>

<style>
	label[data-part='root'] {
		align-items: flex-start;
	}

	label > [data-part='control'] {
		flex-shrink: 0;
	}

	input {
		position: absolute;
		width: 1px;
		height: 1px;
		opacity: 0;
	}

	[data-part='label'] :global(a) {
		font-weight: var(--font-weight-semibold);
	}
</style>
