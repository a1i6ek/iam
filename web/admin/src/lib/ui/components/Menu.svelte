<script module lang="ts">
	export type MenuItem =
		| { separator: true }
		| {
				separator?: false;
				label: string;
				hint?: string;
				icon?: string;
				href?: string;
				checked?: boolean;
				current?: boolean;
				danger?: boolean;
				disabled?: boolean;
				lang?: string;
				/** Opens in a tab of its own. */
				external?: boolean;
				onselect?: (trigger: HTMLElement) => void;
		  };
</script>

<script lang="ts">
	import type { Snippet } from 'svelte';
	import { tick } from 'svelte';
	import { anchored } from '../lib/anchor';

	type Props = {
		items: MenuItem[];
		label: string;
		icon?: string;
		button?: Snippet;
		header?: Snippet;
		busy?: boolean;
		align?: 'start' | 'end';
		bare?: boolean;
		round?: boolean;
	};

	let {
		items,
		label,
		icon,
		button,
		header,
		busy = false,
		align = 'end',
		bare = false,
		round = false
	}: Props = $props();

	const uid = $props.id();
	const menuId = `menu-${uid}`;

	let root = $state<HTMLDivElement>();
	let trigger = $state<HTMLButtonElement>();
	let list = $state<HTMLDivElement>();
	let open = $state(false);

	const radio = $derived(items.some((item) => !item.separator && item.checked !== undefined));

	function entries(): HTMLElement[] {
		return [
			...(list?.querySelectorAll<HTMLElement>('[data-item]:not([aria-disabled="true"])') ?? [])
		];
	}

	async function show(focus: 'chosen' | 'first' | 'last' = 'chosen') {
		open = true;
		await tick();

		const all = entries();
		const chosen = all.find(
			(entry) =>
				entry.getAttribute('aria-checked') === 'true' ||
				entry.getAttribute('aria-current') === 'page'
		);
		const target = focus === 'last' ? all.at(-1) : focus === 'chosen' && chosen ? chosen : all[0];
		target?.focus();
	}

	function close(focus = true) {
		if (!open) return;

		open = false;
		if (focus) trigger?.focus();
	}

	function move(by: number | 'first' | 'last') {
		const all = entries();
		const at = all.indexOf(document.activeElement as HTMLElement);
		const next =
			by === 'first'
				? 0
				: by === 'last'
					? all.length - 1
					: (Math.max(at, 0) + by + all.length) % all.length;
		all[next]?.focus();
	}

	let typed = '';
	let typedAt = 0;

	function seek(key: string) {
		const now = Date.now();
		typed = now - typedAt > 700 ? key : typed + key;
		typedAt = now;

		const all = entries();
		const at = all.indexOf(document.activeElement as HTMLElement);
		const order = [...all.keys()].map((step) => (at + 1 + step) % all.length);
		const found = order.find((index) =>
			(all[index].dataset.label ?? '').toLocaleLowerCase().startsWith(typed.toLocaleLowerCase())
		);
		if (found !== undefined) all[found].focus();
	}

	function onTriggerKey(event: KeyboardEvent) {
		if (event.key === 'ArrowDown' || event.key === 'Enter' || event.key === ' ') {
			event.preventDefault();
			void show(event.key === 'ArrowDown' ? 'first' : 'chosen');
		} else if (event.key === 'ArrowUp') {
			event.preventDefault();
			void show('last');
		}
	}

	function onMenuKey(event: KeyboardEvent) {
		switch (event.key) {
			case 'ArrowDown':
				event.preventDefault();
				move(1);
				break;
			case 'ArrowUp':
				event.preventDefault();
				move(-1);
				break;
			case 'Home':
				event.preventDefault();
				move('first');
				break;
			case 'End':
				event.preventDefault();
				move('last');
				break;
			case 'Escape':
				event.preventDefault();
				event.stopPropagation();
				close();
				break;
			case 'Tab':
				close(false);
				break;
			default:
				if (event.key.length === 1 && !event.metaKey && !event.ctrlKey && !event.altKey) {
					seek(event.key);
				}
		}
	}

	function choose(item: Extract<MenuItem, { label: string }>) {
		if (item.disabled) return;

		close();
		if (!item.href && trigger) item.onselect?.(trigger);
	}

	function outside(event: PointerEvent) {
		if (open && root && !root.contains(event.target as Node)) close(false);
	}
</script>

<svelte:document onpointerdown={outside} />

<div class="menu" data-open={open || undefined} bind:this={root}>
	<button
		bind:this={trigger}
		type="button"
		class={icon ? 'control' : 'trigger'}
		data-icon={icon ? '' : undefined}
		data-size={icon ? 'md' : undefined}
		data-variant={icon ? 'ghost' : undefined}
		data-palette={icon ? 'neutral' : undefined}
		data-kind={icon ? undefined : bare ? 'bare' : round ? 'round' : 'custom'}
		aria-label={label}
		aria-haspopup="menu"
		aria-expanded={open}
		aria-controls={open ? menuId : undefined}
		aria-busy={busy || undefined}
		onclick={() => (open ? close() : show())}
		onkeydown={onTriggerKey}
	>
		{#if icon}
			<i class={icon} aria-hidden="true"></i>
		{:else if button}
			{@render button()}
		{/if}
	</button>

	{#if open}
		<!-- svelte-ignore a11y_interactive_supports_focus -->
		<div
			bind:this={list}
			id={menuId}
			class="list"
			data-ground="card"
			data-radio={radio || undefined}
			role="menu"
			aria-label={label}
			onkeydown={onMenuKey}
			{@attach anchored(() => trigger, { align })}
		>
			{#if header}
				<div class="header">{@render header()}</div>
			{/if}

			{#each items as item, index (index)}
				{#if item.separator}
					<div class="separator" role="separator"></div>
				{:else if item.href}
					<!-- eslint-disable svelte/no-navigation-without-resolve -->
					<a
						data-item
						data-label={item.label}
						data-danger={item.danger || undefined}
						role="menuitem"
						tabindex="-1"
						href={item.href}
						aria-current={item.current ? 'page' : undefined}
						lang={item.lang}
						target={item.external ? '_blank' : undefined}
						rel={item.external ? 'noreferrer noopener' : undefined}
						onclick={() => choose(item)}
					>
						{#if item.icon}<i class="{item.icon} icon" aria-hidden="true"></i>{/if}
						<span class="names">
							<span class="label" title={item.label}>{item.label}</span>
							{#if item.hint}<span class="hint">{item.hint}</span>{/if}
						</span>
						{#if item.external}
							<i class="ri-external-link-line away" aria-hidden="true"></i>
						{/if}
					</a>
					<!-- eslint-enable svelte/no-navigation-without-resolve -->
				{:else}
					<button
						type="button"
						data-item
						data-label={item.label}
						data-danger={item.danger || undefined}
						role={radio ? 'menuitemradio' : 'menuitem'}
						tabindex="-1"
						aria-checked={radio ? (item.checked ?? false) : undefined}
						aria-disabled={item.disabled || undefined}
						lang={item.lang}
						onclick={() => choose(item)}
					>
						{#if item.icon}<i class="{item.icon} icon" aria-hidden="true"></i>{/if}
						<span class="names">
							<span class="label" title={item.label}>{item.label}</span>
							{#if item.hint}<span class="hint">{item.hint}</span>{/if}
						</span>
						{#if radio && item.checked}
							<i class="ri-check-line tick" aria-hidden="true"></i>
						{/if}
					</button>
				{/if}
			{/each}
		</div>
	{/if}
</div>

<style>
	.menu {
		position: relative;
		display: inline-flex;
	}

	.trigger {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		gap: var(--space-1);
		height: var(--control-height);
		min-width: var(--control-height);
		margin: 0;
		padding: 0;
		border: 0;
		border-radius: var(--radius-control);
		background: transparent;
		color: var(--vk-icon-secondary);
		font: var(--font-body-sm);
		cursor: pointer;
		transition:
			background-color var(--speed),
			color var(--speed);
	}

	.trigger[data-kind='custom'] {
		padding: 0 var(--space-1);
		color: var(--color-text);
	}

	.trigger:hover,
	.menu[data-open] .trigger {
		background: var(--vk-hover);
		color: var(--color-text);
	}

	.trigger[data-kind='bare'],
	.trigger[data-kind='bare']:hover,
	.menu[data-open] .trigger[data-kind='bare'] {
		height: auto;
		min-width: 0;
		border-radius: var(--radius-round);
		background: transparent;
	}

	.trigger[data-kind='round'] {
		width: var(--control-height);
		border-radius: var(--radius-round);
	}

	.trigger:focus-visible {
		outline: 2px solid var(--color-focus);
		outline-offset: 1px;
	}

	.trigger[aria-busy='true'] {
		cursor: progress;
		opacity: 0.6;
	}

	.list {
		position: fixed;
		inset: auto;
		z-index: 30;
		display: flex;
		flex-direction: column;
		margin: 0;
		border: 0;
		color: var(--color-text);
		width: 17.5rem;
		max-width: min(20rem, calc(100vw - 2 * var(--space-2)));
		max-height: min(28rem, 70dvh);
		padding: var(--space-2) 0;
		overflow-y: auto;
		border-radius: var(--radius-popover);
		background: var(--popover-surface);
		box-shadow: var(--shadow-md);
		animation: rise var(--speed-slow) var(--ease-platform);
	}

	@keyframes rise {
		from {
			opacity: 0;
			transform: translateY(var(--space-1));
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.list {
			animation: none;
		}
	}

	.header {
		padding: var(--space-2) var(--space-4) var(--space-3);
		margin-bottom: var(--space-2);
		border-bottom: var(--vk-border-width) solid var(--color-border);
	}

	.separator {
		height: var(--vk-border-width);
		margin: var(--space-2) var(--space-4);
		background: var(--color-border);
	}

	[data-item] {
		display: flex;
		flex: none;
		align-items: center;
		gap: var(--space-3);
		width: 100%;
		min-height: var(--field-height);
		margin: 0;
		padding: var(--space-2) var(--space-4);
		border: 0;
		border-radius: 0;
		background: transparent;
		color: var(--color-text);
		font: var(--font-body-lg);
		text-align: start;
		text-decoration: none;
		cursor: pointer;
		outline: none;
		transition: background-color var(--speed-fast);
	}

	[data-item]:hover,
	[data-item]:focus-visible {
		background: var(--vk-hover);
	}

	[data-item]:focus-visible {
		outline: 2px solid var(--color-focus);
		outline-offset: -2px;
	}

	[data-item][aria-current='page'] {
		color: var(--color-link);
		font-weight: var(--font-weight-medium);
	}

	[data-item][aria-current='page'] .icon {
		color: inherit;
	}

	[data-item][data-danger] {
		color: var(--color-danger);
	}

	[data-item][aria-disabled='true'] {
		cursor: not-allowed;
		opacity: 0.52;
	}

	.icon {
		display: flex;
		flex: none;
		color: var(--vk-stroke-accent);
		font-size: var(--field-icon-sm);
	}

	[data-item][data-danger] .icon {
		color: inherit;
	}

	.away {
		color: var(--color-text-hint);
	}

	.names {
		display: flex;
		flex: 1;
		flex-direction: column;
		min-width: 0;
	}

	.label,
	.hint {
		overflow: hidden;
		white-space: nowrap;
		text-overflow: ellipsis;
	}

	.hint {
		color: var(--color-text-hint);
		font: var(--font-caption);
	}

	.tick {
		display: flex;
		flex: none;
		margin-inline-start: var(--space-2);
		color: var(--vk-stroke-accent);
		font-size: var(--icon-md);
	}

	.list[data-radio] {
		width: auto;
		min-width: 12rem;
	}
</style>
