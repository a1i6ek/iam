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

<figure class="m-0 flex w-full flex-col gap-3">
	{#if series.length > 1 || href}
		<figcaption class="text-muted-foreground flex flex-wrap items-center gap-x-4 gap-y-1 text-xs">
			{#if series.length > 1}
				{#each series as one (one.label)}
					<span class="inline-flex items-center gap-1.5">
						<span class="size-2.5 rounded-[3px]" style:background={one.color} aria-hidden="true"
						></span>
						{one.label}
					</span>
				{/each}
			{/if}
			{#if href}<span class="ml-auto hidden sm:inline">Choose a day to see its entries</span>{/if}
		</figcaption>
	{/if}

	<div
		class="focus-visible:ring-ring/50 relative w-full rounded-md outline-none focus-visible:ring-3"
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
				class={['block overflow-visible', href && 'cursor-pointer']}
				aria-hidden="true"
				onpointermove={track}
				onpointerleave={() => !keyboard && (active = null)}
				onclick={() => open(active)}
			>
				{#each ticks as tick (tick)}
					<line
						class={tick === 0 ? 'stroke-border' : 'stroke-border/60'}
						x1={pad.left}
						x2={width - pad.right}
						y1={baseline - scale(tick)}
						y2={baseline - scale(tick)}
						shape-rendering="crispEdges"
					/>
					<text
						class="fill-muted-foreground text-[11px] tabular-nums"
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
						class="fill-muted/70"
						x={pad.left + band * active}
						y={pad.top}
						width={band}
						height={plotHeight}
						rx="4"
					/>
				{/if}

				{#each columns as column, index (days[index].day)}
					<g
						class={[
							'transition-opacity duration-150',
							active !== null && active !== index && 'opacity-40'
						]}
					>
						{#each column.parts as part, at (at)}
							{#if part}<path style:fill={series[at].color} d={part} />{/if}
						{/each}
					</g>
				{/each}

				{#if peak !== -1 && active === null}
					<text
						class="fill-foreground text-[11px] font-medium tabular-nums"
						x={centre(peak)}
						y={columns[peak].top - 6}
						text-anchor="middle"
					>
						{totals[peak].toLocaleString('en')}
					</text>
				{/if}

				{#each days as day, index (day.day)}
					{#if labelled.has(index)}
						<text
							class={[
								'text-[11px]',
								index === active ? 'fill-foreground font-medium' : 'fill-muted-foreground'
							]}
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
				<div
					class="bg-popover text-popover-foreground ring-foreground/10 pointer-events-none absolute z-10 grid min-w-40 -translate-x-1/2 -translate-y-[calc(100%+8px)] gap-1.5 rounded-lg px-2.5 py-2 text-xs shadow-md ring-1"
					style:left="{tip.left}px"
					style:top="{tip.top}px"
					aria-hidden="true"
				>
					<div class="flex items-baseline gap-3 font-medium">
						{tip.name}
						{#if series.length === 1}
							<span class="ml-auto tabular-nums">{tip.total.toLocaleString('en')}</span>
						{/if}
					</div>
					{#if series.length > 1}
						<div class="grid gap-1">
							{#each [...series].reverse() as one (one.label)}
								<div class="flex items-center gap-2">
									<span class="h-0.5 w-3 rounded-full" style:background={one.color}></span>
									<span class="text-muted-foreground">{one.label}</span>
									<span class="ml-auto font-medium tabular-nums">
										{one.value(tip.day).toLocaleString('en')}
									</span>
								</div>
							{/each}
						</div>
					{/if}
					{#if href}
						<div class="text-muted-foreground border-t pt-1.5">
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
