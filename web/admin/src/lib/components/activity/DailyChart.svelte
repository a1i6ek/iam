<script lang="ts" module>
	export type Series<Day> = {
		label: string;
		/** A CSS colour, a token: the mark's, never its text's. */
		color: string;
		value: (day: Day) => number;
	};
</script>

<script lang="ts" generics="Day extends { day: string }">
	import { goto } from '$app/navigation';
	import { countOf, formatShortDay } from '#lib/utils/format.js';
	import { columnPath, countAxis, tickLabel } from './chart';

	type Props = {
		days: Day[];
		/** Stacked from the baseline up, the first at the base. */
		series: Series<Day>[];
		/** What one counted thing is called, for the readout: "sign-in". */
		noun: string;
		label: string;
		height?: number;
		href?: (day: string) => string;
	};

	let { days, series, noun, label, height = 200, href }: Props = $props();

	let width = $state(0);
	const pad = { top: 18, right: 4, bottom: 26, left: 36 };
	// The surface between stacked parts, and the most a column is wide.
	const gap = 2;
	const widest = 24;

	const plotWidth = $derived(Math.max(0, width - pad.left - pad.right));
	const plotHeight = $derived(height - pad.top - pad.bottom);
	const baseline = $derived(pad.top + plotHeight);

	const totals = $derived(days.map((day) => series.reduce((sum, one) => sum + one.value(day), 0)));
	const ticks = $derived(countAxis(Math.max(0, ...totals)));
	const ceiling = $derived(ticks.at(-1) ?? 1);

	const band = $derived(days.length > 0 ? plotWidth / days.length : 0);
	const columnWidth = $derived(Math.max(2, Math.min(widest, band * 0.62)));
	const scale = (value: number) => (value / ceiling) * plotHeight;
	const centre = (index: number) => pad.left + band * index + band / 2;

	// Each day's parts, bottom up, a surface gap between them; only the top
	// one is rounded.
	const columns = $derived(
		days.map((day, index) => {
			const x = centre(index) - columnWidth / 2;
			let floor = baseline;
			const shown = series.map((one) => scale(one.value(day)));
			const top = shown.findLastIndex((size) => size > 0);
			const parts = shown.map((size, part) => {
				if (size <= 0) return '';
				const drawn = part === 0 ? size : Math.max(0, size - gap);
				const path = columnPath(x, floor - size, columnWidth, drawn, part === top);
				floor -= size;
				return path;
			});
			return { parts, top: floor };
		})
	);

	// One number on the chart: the busiest day's, on its cap.
	const peak = $derived.by(() => {
		let best = -1;
		totals.forEach((total, index) => {
			if (total > 0 && (best === -1 || total > totals[best])) best = index;
		});
		return best;
	});

	const labelled = $derived.by(() => {
		const room = Math.max(1, Math.floor(plotWidth / 64));
		const every = Math.max(1, Math.ceil(days.length / room));

		return new Set(
			days.map((_, index) => index).filter((index) => (days.length - 1 - index) % every === 0)
		);
	});

	const dayName = (index: number) =>
		index === days.length - 1 ? 'Today' : formatShortDay(days[index].day);

	let active = $state<number | null>(null);
	let keyboard = $state(false);

	function track(event: PointerEvent) {
		const box = (event.currentTarget as SVGElement).getBoundingClientRect();
		const x = event.clientX - box.left - pad.left;
		keyboard = false;
		active =
			x < 0 || x > plotWidth || band === 0 ? null : Math.min(days.length - 1, Math.floor(x / band));
	}

	function open(index: number | null) {
		if (index === null || !href) return;
		// The caller resolved the address.
		// eslint-disable-next-line svelte/no-navigation-without-resolve
		void goto(href(days[index].day));
	}

	function onKeydown(event: KeyboardEvent) {
		const last = days.length - 1;
		if (last < 0) return;
		const from = active ?? last;
		const moves: Record<string, number> = {
			ArrowLeft: Math.max(0, from - 1),
			ArrowRight: Math.min(last, from + 1),
			Home: 0,
			End: last
		};
		if (event.key in moves) {
			event.preventDefault();
			keyboard = true;
			active = moves[event.key];
		} else if (event.key === 'Enter' && active !== null) {
			event.preventDefault();
			open(active);
		} else if (event.key === 'Escape') {
			active = null;
		}
	}

	const spoken = $derived.by(() => {
		const index = active ?? days.length - 1;
		if (!days[index]) return 'No days';
		const parts = series.map(
			(one) => `${one.label}: ${one.value(days[index]).toLocaleString('en')}`
		);
		return `${formatShortDay(days[index].day)}: ${parts.join(', ')}`;
	});

	const tip = $derived.by(() => {
		if (active === null || !days[active]) return null;
		const half = 88;

		return {
			day: days[active],
			total: totals[active],
			name: dayName(active),
			left: Math.min(Math.max(centre(active), half), Math.max(half, width - half)),
			top: Math.max(pad.top, columns[active].top)
		};
	});
</script>

<figure>
	{#if series.length > 1 || href}
		<figcaption>
			{#if series.length > 1}
				{#each series as one (one.label)}
					<span class="key">
						<span class="swatch" style:background={one.color} aria-hidden="true"></span>
						{one.label}
					</span>
				{/each}
			{/if}
			{#if href}<span class="advice">Choose a day to see its entries</span>{/if}
		</figcaption>
	{/if}

	<div
		class="plot"
		bind:clientWidth={width}
		role="slider"
		aria-label="{label}{href ? ', Enter opens the day chosen' : ''}"
		aria-valuemin={0}
		aria-valuemax={Math.max(0, days.length - 1)}
		aria-valuenow={active ?? Math.max(0, days.length - 1)}
		aria-valuetext={spoken}
		tabindex="0"
		onkeydown={onKeydown}
		onblur={() => keyboard && (active = null)}
	>
		{#if width > 0}
			<svg
				{width}
				{height}
				class:opens={href}
				aria-hidden="true"
				onpointermove={track}
				onpointerleave={() => !keyboard && (active = null)}
				onclick={() => open(active)}
			>
				{#each ticks as tick (tick)}
					<line
						class={['line', { faint: tick !== 0 }]}
						x1={pad.left}
						x2={width - pad.right}
						y1={baseline - scale(tick)}
						y2={baseline - scale(tick)}
						shape-rendering="crispEdges"
					/>
					<text
						class="tick"
						x={pad.left - 8}
						y={baseline - scale(tick)}
						text-anchor="end"
						dominant-baseline="middle"
					>
						{tickLabel(tick, ceiling)}
					</text>
				{/each}

				{#if active !== null}
					<rect
						class="band"
						x={pad.left + band * active}
						y={pad.top}
						width={band}
						height={plotHeight}
						rx="4"
					/>
				{/if}

				{#each columns as column, index (days[index].day)}
					<g class="column" class:dimmed={active !== null && active !== index}>
						{#each column.parts as part, at (at)}
							{#if part}<path style:fill={series[at].color} d={part} />{/if}
						{/each}
					</g>
				{/each}

				{#if peak !== -1 && active === null}
					<text class="tick strong" x={centre(peak)} y={columns[peak].top - 6} text-anchor="middle">
						{totals[peak].toLocaleString('en')}
					</text>
				{/if}

				{#each days as day, index (day.day)}
					{#if labelled.has(index)}
						<text
							class="tick"
							class:strong={index === active}
							x={centre(index)}
							y={height - 6}
							text-anchor="middle"
						>
							{dayName(index)}
						</text>
					{/if}
				{/each}
			</svg>

			{#if tip}
				<div class="tip" style:left="{tip.left}px" style:top="{tip.top}px" aria-hidden="true">
					<div class="row strong">
						{tip.name}
						{#if series.length === 1}
							<span class="number">{tip.total.toLocaleString('en')}</span>
						{/if}
					</div>
					{#if series.length > 1}
						{#each [...series].reverse() as one (one.label)}
							<div class="row">
								<span class="swatch" style:background={one.color}></span>
								<span>{one.label}</span>
								<span class="number">
									{one.value(tip.day).toLocaleString('en')}
								</span>
							</div>
						{/each}
					{/if}
					{#if href}
						<div class="more">
							{keyboard ? 'Press Enter' : 'Click'} to see the entries
						</div>
					{/if}
				</div>
			{/if}
		{/if}
	</div>

	<table class="sr-only">
		<caption>{label}</caption>
		<thead>
			<tr>
				<th scope="col">Day</th>
				{#each series as one (one.label)}<th scope="col">{one.label}</th>{/each}
			</tr>
		</thead>
		<tbody>
			{#each days as day (day.day)}
				<tr>
					<th scope="row">
						{#if href}
							<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -->
							<a href={href(day.day)}>{formatShortDay(day.day)}</a>
						{:else}
							{formatShortDay(day.day)}
						{/if}
					</th>
					{#each series as one (one.label)}
						<td>{countOf(one.value(day), noun)}</td>
					{/each}
				</tr>
			{/each}
		</tbody>
	</table>
</figure>

<style>
	figure {
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
		width: 100%;
		margin: 0;
	}

	figcaption {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-1) var(--space-4);
		color: var(--color-text-hint);
		font: var(--font-caption);
	}

	.key,
	.row {
		display: flex;
		align-items: center;
		gap: var(--nudge-6);
	}

	.swatch {
		flex: none;
		width: 10px;
		height: 10px;
		border-radius: var(--nudge-3);
	}

	.advice {
		margin-left: auto;
	}

	.plot {
		position: relative;
		width: 100%;
		border-radius: var(--radius-md);
	}

	svg {
		display: block;
		overflow: visible;
	}

	.opens {
		cursor: pointer;
	}

	.line {
		stroke: var(--color-border);
	}

	.faint {
		opacity: 0.6;
	}

	.tick {
		fill: var(--color-text-hint);
		font: var(--font-caption);
		font-variant-numeric: tabular-nums;
	}

	.strong {
		font-weight: var(--font-weight-medium);
	}

	.tick.strong {
		fill: var(--color-text);
	}

	.band {
		fill: var(--vk-hover);
	}

	.column {
		transition: opacity var(--speed);
	}

	.dimmed {
		opacity: 0.4;
	}

	.tip {
		position: absolute;
		z-index: 10;
		display: grid;
		gap: var(--nudge-6);
		min-width: 11rem;
		padding: var(--space-2) var(--space-3);
		border-radius: var(--radius-lg);
		background: var(--popover-surface);
		box-shadow: var(--shadow-md);
		font: var(--font-caption);
		pointer-events: none;
		transform: translate(-50%, calc(-100% - var(--space-2)));
	}

	.number {
		margin-left: auto;
		font-weight: var(--font-weight-medium);
		font-variant-numeric: tabular-nums;
	}

	.more {
		padding-top: var(--nudge-6);
		border-top: var(--vk-border-width) solid var(--color-border);
		color: var(--color-text-hint);
	}

	@media (max-width: 40rem) {
		.advice {
			display: none;
		}
	}
</style>
