<script module lang="ts">
	import type { IconName } from '../lib/icon';

	export type Tab = {
		value: string;
		label: string;
		icon?: IconName;
		count?: number;
		disabled?: boolean;
	};
</script>

<script lang="ts">
	type Props = {
		tabs: Tab[];
		value: string;
		label: string;
		/** Names the tabs' panels when there are some (Tabs); a strip that only
		    changes what one list shows has none. */
		panelId?: (value: string) => string;
		tabId?: (value: string) => string;
		onchange?: (value: string) => void;
	};

	let { tabs, value = $bindable(), label, panelId, tabId, onchange }: Props = $props();

	let list = $state<HTMLDivElement>();

	function choose(next: string) {
		if (next === value) return;
		value = next;
		onchange?.(next);
	}

	$effect(() => {
		void value;
		list
			?.querySelector('[aria-selected="true"]')
			?.scrollIntoView?.({ block: 'nearest', inline: 'nearest' });
	});

	function keydown(event: KeyboardEvent) {
		const usable = tabs.filter((tab) => !tab.disabled);
		const at = usable.findIndex((tab) => tab.value === value);
		const next = { ArrowRight: at + 1, ArrowLeft: at - 1, Home: 0, End: usable.length - 1 }[
			event.key
		];
		if (next === undefined || usable.length === 0) return;

		event.preventDefault();
		const tab = usable[(next + usable.length) % usable.length];
		list?.querySelector<HTMLElement>(`[data-value="${CSS.escape(tab.value)}"]`)?.focus();
		choose(tab.value);
	}
</script>

<div
	bind:this={list}
	class="tabs"
	role="tablist"
	aria-label={label}
	tabindex="-1"
	onkeydown={keydown}
>
	{#each tabs as tab (tab.value)}
		<button
			type="button"
			role="tab"
			id={tabId?.(tab.value)}
			data-value={tab.value}
			aria-selected={tab.value === value}
			aria-controls={panelId?.(tab.value)}
			tabindex={tab.value === value ? 0 : -1}
			disabled={tab.disabled}
			onclick={() => choose(tab.value)}
		>
			{#if tab.icon}<i class={tab.icon} aria-hidden="true"></i>{/if}
			{tab.label}
			{#if tab.count !== undefined}<span class="count">{tab.count}</span>{/if}
		</button>
	{/each}
</div>

<style>
	.tabs {
		display: flex;
		min-width: 0;
		overflow-x: auto;
		box-shadow: inset 0 calc(-1 * var(--vk-border-width)) var(--color-border);
		scrollbar-width: none;
	}

	button {
		position: relative;
		display: inline-flex;
		flex: none;
		align-items: center;
		gap: var(--nudge-6);
		height: 44px;
		margin: 0;
		padding: 0 var(--space-4);
		border: 0;
		border-radius: var(--radius-md);
		background: none;
		color: var(--color-text-hint);
		font: var(--font-heading-xs);
		white-space: nowrap;
		cursor: pointer;
		transition: color var(--speed);
	}

	button:hover:enabled {
		color: var(--color-text);
	}

	button::after {
		position: absolute;
		right: var(--space-4);
		bottom: 0;
		left: var(--space-4);
		height: 2px;
		border-radius: var(--radius-round);
		background: var(--vk-stroke-accent);
		transform: scaleX(0);
		transition: transform var(--speed) ease;
		content: '';
	}

	button[aria-selected='true'] {
		color: var(--color-text);
	}

	button[aria-selected='true']::after {
		transform: none;
	}

	button:focus-visible {
		outline: 2px solid var(--color-focus);
		outline-offset: -2px;
	}

	button:disabled {
		opacity: 0.52;
		cursor: not-allowed;
	}

	.count {
		min-width: 20px;
		padding: 0 var(--nudge-6);
		border-radius: var(--radius-round);
		background: var(--fill-chip);
		color: var(--color-text-hint);
		font: var(--font-caption);
		line-height: var(--line-height-md);
		text-align: center;
		font-variant-numeric: tabular-nums;
	}
</style>
