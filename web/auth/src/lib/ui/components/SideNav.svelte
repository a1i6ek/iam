<script module lang="ts">
	import type { IconName } from '../lib/icon';

	export type SideNavItem = {
		href: string;
		label: string;
		icon: IconName;
		/** Drawn in place of the icon on the page it leads to. */
		currentIcon?: IconName;
		current?: boolean;
	};

	export type SideNavGroup = {
		id: string;
		label: string;
		items: SideNavItem[];
		/** Folded away under its name. */
		closed?: boolean;
	};
</script>

<script lang="ts">
	import type { Attachment } from 'svelte/attachments';
	import { useLabels } from '../lib/labels';
	import Tooltip from './Tooltip.svelte';

	type Props = {
		/** What the menu is of, for a screen reader. */
		label: string;
		groups: SideNavGroup[];
		/** Icons only, each named in a tooltip. An icon stands where it stood, so
		    nothing jumps sideways as the menu folds. */
		mini?: boolean;
		ontoggle?: (id: string) => void;
	};

	let { label, groups, mini = false, ontoggle }: Props = $props();

	const labels = useLabels();
	const uid = $props.id();

	const holdsCurrent = (group: SideNavGroup) => group.items.some((item) => item.current);

	// A long menu opens at the page you are on, moving nothing but itself.
	const showCurrent: Attachment<HTMLElement> = (nav) => {
		const link = nav.querySelector<HTMLElement>('[aria-current]');
		if (!link) return;

		const room = nav.getBoundingClientRect();
		const place = link.getBoundingClientRect();
		if (place.bottom > room.bottom || place.top < room.top) {
			nav.scrollTop += place.top - room.top - (room.height - place.height) / 2;
		}
	};
</script>

<nav class="side-nav" class:mini aria-label={label} {@attach showCurrent}>
	{#each groups as group (group.id)}
		{@const open = mini || !group.closed}
		<section>
			<div class="heading" inert={mini}>
				<button
					type="button"
					aria-expanded={open}
					aria-controls="{uid}-{group.id}"
					onclick={() => ontoggle?.(group.id)}
				>
					<span>{group.label}</span>
					{#if !open && holdsCurrent(group)}
						<span class="dot" role="img" aria-label={labels.holdsCurrent}></span>
					{/if}
					<i class="ri-arrow-down-s-line" aria-hidden="true"></i>
				</button>
			</div>

			<div class="fold" id="{uid}-{group.id}" data-closed={open ? undefined : ''} inert={!open}>
				<ul aria-label={group.label}>
					{#each group.items as item (item.href)}
						<li>
							<Tooltip label={item.label} placement="right" disabled={!mini}>
								<!-- eslint-disable svelte/no-navigation-without-resolve -->
								<a
									href={item.href}
									aria-current={item.current ? 'page' : undefined}
									aria-label={mini ? item.label : undefined}
								>
									<i
										class={item.current ? (item.currentIcon ?? item.icon) : item.icon}
										aria-hidden="true"
									></i>
									<span>{item.label}</span>
								</a>
							</Tooltip>
						</li>
					{/each}
				</ul>
			</div>
		</section>
	{/each}
</nav>

<style>
	/* The shades at its ends show only while there is more that way: the two
	   covers scroll with what is inside, the two shades stay. */
	.side-nav {
		--cover: var(--space-6);
		--shade: var(--nudge-12);

		height: 100%;
		padding: var(--space-2) var(--space-3) var(--space-3);
		overflow: hidden auto;
		overscroll-behavior: contain;
		background:
			linear-gradient(var(--color-surface) 30%, transparent) top / 100% var(--cover) no-repeat local,
			linear-gradient(transparent, var(--color-surface) 70%) bottom / 100% var(--cover) no-repeat
				local,
			linear-gradient(var(--vk-pressed), transparent) top / 100% var(--shade) no-repeat scroll,
			linear-gradient(transparent, var(--vk-pressed)) bottom / 100% var(--shade) no-repeat scroll,
			var(--color-surface);
		scrollbar-width: none;
	}

	.heading {
		display: flex;
		align-items: center;
		height: var(--side-nav-heading);
		overflow: hidden;
		transition:
			height var(--speed-slow) var(--ease-platform),
			margin var(--speed-slow) var(--ease-platform);
	}

	section + section .heading {
		margin-top: var(--space-2);
	}

	button {
		display: flex;
		align-items: center;
		gap: var(--nudge-6);
		width: 100%;
		height: 100%;
		margin: 0;
		padding: 0 var(--nudge-6) 0 var(--nudge-9);
		border: 0;
		border-radius: var(--radius-sm);
		background: none;
		color: var(--color-text-hint);
		font: var(--font-caption);
		text-align: start;
		white-space: nowrap;
		cursor: pointer;
		transition: opacity var(--speed);
	}

	button i {
		display: flex;
		margin-left: auto;
		font-size: var(--icon-md);
		transition: rotate var(--speed-slow) var(--ease-platform);
	}

	button[aria-expanded='false'] i {
		rotate: -90deg;
	}

	.dot {
		flex: none;
		width: var(--nudge-6);
		height: var(--nudge-6);
		border-radius: var(--radius-round);
		background: var(--vk-brand);
	}

	.fold {
		display: grid;
		grid-template-rows: 1fr;
		grid-template-columns: minmax(0, 1fr);
		transition: grid-template-rows var(--speed-slow) var(--ease-platform);
	}

	.fold[data-closed] {
		grid-template-rows: 0fr;
	}

	/* Clipped only as it folds: an open one shows its focus rings whole. */
	ul {
		display: flex;
		flex-direction: column;
		gap: var(--nudge-2);
		min-height: 0;
		margin: 0;
		padding: 0;
		overflow: clip;
		overflow-clip-margin: var(--nudge-4);
		list-style: none;
	}

	.fold[data-closed] ul {
		overflow: hidden;
	}

	a {
		display: flex;
		align-items: center;
		gap: var(--nudge-12);
		height: var(--side-nav-item);
		padding: 0 var(--nudge-9);
		overflow: hidden;
		border-radius: var(--radius-md);
		color: var(--color-text);
		font: var(--font-body);
		text-decoration: none;
		-webkit-tap-highlight-color: transparent;
		transition:
			background-color var(--speed-fast),
			color var(--speed-fast);
	}

	a i {
		display: flex;
		flex: none;
		color: var(--color-text-hint);
		font-size: var(--field-icon-sm);
		transition: color var(--speed-fast);
	}

	a span {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		transition: opacity var(--speed-slow);
	}

	a:active {
		background: var(--vk-pressed);
	}

	@media (hover: hover) {
		button:hover {
			background: var(--vk-hover);
			color: var(--color-text);
		}

		a:hover {
			background: var(--vk-hover);
			text-decoration: none;
		}

		a:hover i {
			color: var(--color-text);
		}
	}

	a[aria-current='page'] {
		background: var(--vk-info-soft);
		color: var(--vk-info-text);
		font-weight: var(--font-weight-medium);
	}

	a[aria-current='page'] i {
		color: inherit;
	}

	a:focus-visible,
	button:focus-visible {
		outline: var(--vk-border-width-focus) solid var(--color-focus);
		outline-offset: calc(-1 * var(--vk-border-width-focus));
	}

	/* A rule stands where a group's name stood. */
	.mini .heading {
		height: var(--vk-border-width);
		background: var(--color-border);
	}

	.mini section + section .heading {
		margin: var(--space-2) 0;
	}

	.mini section:first-child .heading {
		height: 0;
	}

	.mini button,
	.mini a span {
		opacity: 0;
	}

	@media (prefers-reduced-motion: reduce) {
		.side-nav * {
			transition: none;
		}
	}
</style>
