<script lang="ts">
	import Switch from './Switch.svelte';

	type Props = {
		label: string;
		description?: string;
		checked: boolean;
		disabled?: boolean;
		id?: string;
		name?: string;
		onchange?: (checked: boolean) => void;
	};

	let {
		label,
		description,
		checked = $bindable(false),
		disabled = false,
		id,
		name,
		onchange
	}: Props = $props();

	const uid = $props.id();
	const switchId = $derived(id ?? `switch-${uid}`);
</script>

<!-- One setting to a row, the switch at its end. The class is what a form
     section draws rules between. -->
<div class="switch-field">
	<label class="words" class:disabled for={switchId}>
		<span id="{switchId}-label">{label}</span>
		{#if description}<span class="description" id="{switchId}-about">{description}</span>{/if}
	</label>
	<Switch
		id={switchId}
		{name}
		{disabled}
		bind:checked
		{onchange}
		labelledby="{switchId}-label"
		describedby={description ? `${switchId}-about` : undefined}
	/>
</div>

<style>
	.switch-field {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-4);
		padding: var(--space-3) 0;
	}

	:global(.switch-field) + .switch-field {
		border-top: var(--vk-border-width) solid var(--color-border);
	}

	.words {
		display: flex;
		flex: 1;
		flex-direction: column;
		gap: var(--nudge-2);
		min-width: 0;
		font: var(--font-body);
		cursor: pointer;
	}

	.words.disabled {
		cursor: not-allowed;
	}

	.description {
		color: var(--color-text-hint);
		font: var(--font-body-sm);
	}
</style>
