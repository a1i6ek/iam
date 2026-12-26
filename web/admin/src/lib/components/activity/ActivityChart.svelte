<script lang="ts">
	import { goto } from '$app/navigation';
	import type { Overview } from '#lib/api/index.js';
	import { countOf, formatShortDay } from '#lib/utils/format.js';
	import { columnPath, countAxis, tickLabel } from './chart';

	type Props = {
		daily: Overview['daily'];
		href?: (day: string) => string;
	};

	let { daily, href }: Props = $props();

	let width = $state(0);
	const height = 200;
	const pad = { top: 16, right: 4, bottom: 26, left: 36 };
	// The surface between stacked parts, and the most a column is wide.
	const gap = 2;
	const widest = 24;

	const plotWidth = $derived(Math.max(0, width - pad.left - pad.right));
	const plotHeight = height - pad.top - pad.bottom;
	const baseline = pad.top + plotHeight;

	const ticks = $derived(countAxis(Math.max(0, ...daily.map((day) => day.events))));
	const ceiling = $derived(ticks.at(-1) ?? 1);

	const band = $derived(daily.length > 0 ? plotWidth / daily.length : 0);
	const columnWidth = $derived(Math.max(2, Math.min(widest, band * 0.62)));
	const scale = (value: number) => (value / ceiling) * plotHeight;
	const centre = (index: number) => pad.left + band * index + band / 2;

	const anyRefused = $derived(daily.some((day) => day.failures > 0));

	// Each day: its refused sign-ins at the base, every other event above them.
	const columns = $derived(
		daily.map((day, index) => {
			const x = centre(index) - columnWidth / 2;
			const refused = Math.min(day.failures, day.events);
			const refusedHeight = scale(refused);
			const otherHeight = scale(day.events - refused);
			const split = refusedHeight > 0 && otherHeight > 0;
			const otherShown = split ? Math.max(0, otherHeight - gap) : otherHeight;

			return {
				day,
				refused: columnPath(
					x,
					baseline - refusedHeight,
					columnWidth,
					refusedHeight,
					otherShown <= 0
				),
				other: columnPath(x, baseline - refusedHeight - otherHeight, columnWidth, otherShown, true),
				top: baseline - refusedHeight - otherHeight
			};
		})
	);

	// One number on the chart: the busiest day's, on its cap.
	const peak = $derived.by(() => {
		let best = -1;
		daily.forEach((day, index) => {
			if (day.events > 0 && (best === -1 || day.events > daily[best].events)) best = index;
		});
		return best;
	});

	const labelled = $derived.by(() => {
		const room = Math.max(1, Math.floor(plotWidth / 64));
		const every = Math.max(1, Math.ceil(daily.length / room));

		return new Set(
			daily.map((_, index) => index).filter((index) => (daily.length - 1 - index) % every === 0)
		);
	});

	let active = $state<number | null>(null);
	let keyboard = $state(false);

	function track(event: PointerEvent) {
		const box = (event.currentTarget as SVGElement).getBoundingClientRect();
		const x = event.clientX - box.left - pad.left;
		keyboard = false;
		active =
			x < 0 || x > plotWidth || band === 0
				? null
				: Math.min(daily.length - 1, Math.floor(x / band));
	}

	function open(index: number | null) {
		if (index === null || !href) return;
		// The caller resolved the address.
		// eslint-disable-next-line svelte/no-navigation-without-resolve
		void goto(href(daily[index].day));
	}

	function onKeydown(event: KeyboardEvent) {
		const last = daily.length - 1;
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
		const day = daily[active ?? daily.length - 1];
		if (!day) return 'No days';
		return `${formatShortDay(day.day)}: ${countOf(day.events, 'event')}, ${countOf(day.failures, 'refused sign-in')}`;
	});

	const tip = $derived.by(() => {
		if (active === null || !daily[active]) return null;
		const day = daily[active];
		const half = 88;

		return {
			day,
			name: active === daily.length - 1 ? 'Today' : formatShortDay(day.day),
			left: Math.min(Math.max(centre(active), half), Math.max(half, width - half)),
			top: Math.max(pad.top, columns[active].top)
		};
	});
</script>

<figure class="m-0 flex w-full flex-col gap-3">
	<figcaption class="text-muted-foreground flex flex-wrap items-center gap-x-4 gap-y-1 text-xs">
		<span class="inline-flex items-center gap-1.5">
			<span class="size-2.5 rounded-[3px] bg-(--chart-events)" aria-hidden="true"></span>
			Events
		</span>
		{#if anyRefused}
			<span class="inline-flex items-center gap-1.5">
				<span class="size-2.5 rounded-[3px] bg-(--chart-refused)" aria-hidden="true"></span>
				Refused sign-ins
			</span>
		{/if}
		{#if href}<span class="ml-auto hidden sm:inline">Choose a day to see its entries</span>{/if}
	</figcaption>

	<div
		class="focus-visible:ring-ring/50 relative w-full rounded-md outline-none focus-visible:ring-3"
		bind:clientWidth={width}
		role="slider"
		aria-label="Events per day{href ? ', Enter opens the day chosen' : ''}"
		aria-valuemin={0}
		aria-valuemax={Math.max(0, daily.length - 1)}
		aria-valuenow={active ?? Math.max(0, daily.length - 1)}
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

				{#each columns as column, index (column.day.day)}
					<g
						class={[
							'transition-opacity duration-150',
							active !== null && active !== index && 'opacity-45'
						]}
					>
						{#if column.other}<path class="fill-(--chart-events)" d={column.other} />{/if}
						{#if column.refused}<path class="fill-(--chart-refused)" d={column.refused} />{/if}
					</g>
				{/each}

				{#if peak !== -1 && active === null}
					<text
						class="fill-foreground text-[11px] font-medium tabular-nums"
						x={centre(peak)}
						y={columns[peak].top - 6}
						text-anchor="middle"
					>
						{daily[peak].events.toLocaleString('en')}
					</text>
				{/if}

				{#each daily as day, index (day.day)}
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
							{index === daily.length - 1 ? 'Today' : formatShortDay(day.day)}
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
					<div class="font-medium">{tip.name}</div>
					<div class="grid gap-1">
						<div class="flex items-center gap-2">
							<span class="h-0.5 w-3 rounded-full bg-(--chart-events)"></span>
							<span class="text-muted-foreground">Events</span>
							<span class="ml-auto font-medium tabular-nums">
								{tip.day.events.toLocaleString('en')}
							</span>
						</div>
						{#if anyRefused}
							<div class="flex items-center gap-2">
								<span class="h-0.5 w-3 rounded-full bg-(--chart-refused)"></span>
								<span class="text-muted-foreground">Refused sign-ins</span>
								<span class="ml-auto font-medium tabular-nums">
									{tip.day.failures.toLocaleString('en')}
								</span>
							</div>
						{/if}
					</div>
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
		<caption>Events per day</caption>
		<thead>
			<tr>
				<th scope="col">Day</th>
				<th scope="col">Events</th>
				<th scope="col">Refused sign-ins</th>
			</tr>
		</thead>
		<tbody>
			{#each daily as day (day.day)}
				<tr>
					<th scope="row">
						{#if href}
							<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -->
							<a href={href(day.day)}>{formatShortDay(day.day)}</a>
						{:else}
							{formatShortDay(day.day)}
						{/if}
					</th>
					<td>{countOf(day.events, 'event')}</td>
					<td>{countOf(day.failures, 'refused sign-in')}</td>
				</tr>
			{/each}
		</tbody>
	</table>
</figure>
