<script module lang="ts">
	import type { IconName } from './icon';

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

	let triggers: HTMLButtonElement[] = $state([]);

	function choose(next: string) {
		value = next;
		onchange?.(next);
	}

	function keydown(event: KeyboardEvent, index: number) {
		const enabled = tabs.map((tab, i) => (tab.disabled ? -1 : i)).filter((i) => i >= 0);
		const at = enabled.indexOf(index);

		let next: number | undefined;
		if (event.key === 'ArrowRight') next = enabled[(at + 1) % enabled.length];
		if (event.key === 'ArrowLeft') next = enabled[(at - 1 + enabled.length) % enabled.length];
		if (event.key === 'Home') next = enabled[0];
		if (event.key === 'End') next = enabled[enabled.length - 1];

		if (next === undefined) return;

		event.preventDefault();
		choose(tabs[next].value);
		triggers[next]?.focus();
	}
</script>

<div class="list" role="tablist" aria-label={label}>
	{#each tabs as tab, index (tab.value)}
		<button
			bind:this={triggers[index]}
			type="button"
			role="tab"
			id={tabId?.(tab.value)}
			aria-controls={panelId?.(tab.value)}
			aria-selected={tab.value === value}
			tabindex={tab.value === value ? 0 : -1}
			disabled={tab.disabled}
			class={{ selected: tab.value === value }}
			onclick={() => choose(tab.value)}
			onkeydown={(event) => keydown(event, index)}
		>
			{#if tab.icon}
				<i class={tab.icon} aria-hidden="true"></i>
			{/if}
			{tab.label}
			{#if tab.count !== undefined}
				<span class="count">{tab.count}</span>
			{/if}
		</button>
	{/each}
</div>

<style>
	.list {
		display: flex;
		gap: var(--space-1);
		overflow-x: auto;
		box-shadow: inset 0 calc(-1 * var(--nudge-2)) 0 var(--color-border);
		scrollbar-width: none;
	}

	.list::-webkit-scrollbar {
		display: none;
	}

	button {
		position: relative;
		display: inline-flex;
		align-items: center;
		gap: var(--nudge-6);
		flex-shrink: 0;
		height: 36px;
		padding: 0 var(--space-2);
		border: none;
		border-radius: var(--radius-md) var(--radius-md) 0 0;
		background: transparent;
		color: var(--color-text-hint);
		font: inherit;
		font-size: var(--font-size-md);
		font-weight: var(--font-weight-medium);
		white-space: nowrap;
		cursor: pointer;
		transition: color var(--speed-fast);
	}

	button::after {
		position: absolute;
		right: 8px;
		bottom: 0;
		left: 8px;
		height: 2px;
		border-radius: var(--radius-xs);
		background: transparent;
		content: '';
		transition: background-color var(--speed-fast);
	}

	button:hover:not(:disabled, .selected) {
		color: var(--color-text);
	}

	button:hover:not(:disabled, .selected)::after {
		background: var(--ring);
	}

	button.selected {
		color: var(--foreground);
	}

	button.selected::after {
		background: var(--foreground);
	}

	button:disabled {
		color: var(--color-text-disabled);
		cursor: not-allowed;
	}

	button:focus-visible {
		outline: 2px solid var(--ring);
		outline-offset: calc(-1 * 2px);
	}

	.count {
		display: inline-grid;
		place-items: center;
		min-width: 20px;
		height: 16px;
		padding: 0 var(--nudge-4);
		border-radius: var(--radius-sm);
		background: var(--secondary);
		color: var(--color-text-hint);
		font-size: var(--font-size-sm);
		font-weight: var(--font-weight-semibold);
	}

	button.selected .count {
		background: var(--accent);
		color: var(--foreground);
	}
</style>
