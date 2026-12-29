<script lang="ts">
	import { SEARCH_KEYS } from '../lib/shortcut';
	import Kbd from './Kbd.svelte';
	import Tooltip from './Tooltip.svelte';

	/** Looks like a search field and opens a SearchDialog. It stands over a
	    SideNav, its icon in line with the menu's, folded or not. */
	type Props = {
		label: string;
		/** The icon only, named in a tooltip. */
		mini?: boolean;
		onclick: () => void;
	};

	let { label, mini = false, onclick }: Props = $props();
</script>

<Tooltip {label} placement="right" disabled={!mini}>
	<button
		type="button"
		class:mini
		aria-label={label}
		aria-haspopup="dialog"
		aria-keyshortcuts={SEARCH_KEYS}
		{onclick}
	>
		<i class="ri-search-line" aria-hidden="true"></i>
		<span class="label">{label}</span>
		<span class="key" aria-hidden="true"><Kbd>/</Kbd></span>
	</button>
</Tooltip>

<style>
	button {
		display: flex;
		align-items: center;
		gap: var(--nudge-12);
		width: 100%;
		height: var(--field-height);
		margin: 0;
		padding: 0 var(--space-2) 0 var(--nudge-9);
		overflow: hidden;
		border: 0;
		border-radius: var(--radius-field);
		background: var(--fill-field);
		color: var(--color-text-hint);
		font: var(--font-body);
		text-align: start;
		white-space: nowrap;
		cursor: pointer;
		-webkit-tap-highlight-color: transparent;
		transition:
			background-color var(--speed-fast),
			color var(--speed-fast);
	}

	i {
		display: flex;
		flex: none;
		font-size: var(--field-icon-sm);
	}

	.label {
		flex: 1;
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
	}

	.label,
	.key {
		transition: opacity var(--speed-slow);
	}

	.mini .label,
	.mini .key {
		opacity: 0;
	}

	button:active {
		background: var(--fill-field-hover);
	}

	@media (hover: hover) {
		button:hover {
			background: var(--fill-field-hover);
			color: var(--color-text);
		}
	}

	/* Nobody presses "/" on a touch screen. */
	@media (hover: none) {
		.key {
			display: none;
		}
	}

	button:focus-visible {
		outline: var(--vk-border-width-focus) solid var(--color-focus);
		outline-offset: calc(-1 * var(--vk-border-width-focus));
	}

	@media (prefers-reduced-motion: reduce) {
		button,
		.label,
		.key {
			transition: none;
		}
	}
</style>
