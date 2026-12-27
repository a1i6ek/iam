<script lang="ts">
	type Props = {
		checked: boolean;
		onchange?: (checked: boolean) => void;
		/** Its words beside it; where another element says them, `labelledby`. */
		label?: string;
		labelledby?: string;
		describedby?: string;
		disabled?: boolean;
		id?: string;
		name?: string;
	};

	let {
		checked = $bindable(false),
		onchange,
		label,
		labelledby,
		describedby,
		disabled = false,
		id,
		name
	}: Props = $props();
</script>

<label class="switch" class:disabled>
	<input
		type="checkbox"
		role="switch"
		{id}
		{name}
		{disabled}
		aria-labelledby={labelledby}
		aria-describedby={describedby}
		bind:checked={
			() => checked,
			(next) => {
				checked = next;
				onchange?.(next);
			}
		}
	/>
	<span class="track" aria-hidden="true"></span>
	{#if label}<span>{label}</span>{/if}
</label>

<style>
	.switch {
		position: relative;
		display: inline-flex;
		align-items: center;
		gap: var(--space-2);
		font: var(--font-body);
		cursor: pointer;
	}

	input {
		position: absolute;
		width: 32px;
		height: 20px;
		margin: 0;
		opacity: 0;
		cursor: inherit;
	}

	.track {
		position: relative;
		flex: none;
		width: 32px;
		height: 20px;
		border-radius: var(--radius-round);
		background: var(--vk-switch-off);
		transition: background-color var(--speed-slow) ease;
	}

	.track::after {
		position: absolute;
		top: 2px;
		left: 2px;
		width: 16px;
		height: 16px;
		border-radius: var(--radius-round);
		background: var(--vk-thumb);
		box-shadow: var(--vk-shadow-raised);
		transition: transform var(--speed-slow) ease;
		content: '';
	}

	.switch:not(.disabled):hover .track::after {
		transform: scale(0.94);
	}

	input:checked + .track {
		background: var(--vk-switch-on);
	}

	input:checked + .track::after {
		transform: translateX(12px);
	}

	.switch:not(.disabled):hover input:checked + .track::after {
		transform: translateX(12px) scale(0.94);
	}

	input:focus-visible + .track {
		outline: var(--vk-border-width-focus) solid var(--vk-focus);
		outline-offset: var(--vk-border-width-focus);
	}

	.disabled {
		cursor: not-allowed;
	}

	.disabled .track {
		opacity: 0.52;
	}

	@media (prefers-reduced-motion: reduce) {
		.track,
		.track::after {
			transition: none;
		}
	}
</style>
