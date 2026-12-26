/** A clean axis for counts from zero: four even steps of 1, 2 or 5 times a power of ten. */
export function countAxis(most: number, intervals = 4): number[] {
	const raw = Math.max(1, most) / intervals;
	const magnitude = 10 ** Math.floor(Math.log10(raw));
	const step = Math.max(1, ([1, 2, 5, 10].find((m) => m * magnitude >= raw) ?? 10) * magnitude);

	return Array.from({ length: intervals + 1 }, (_, index) => index * step);
}

/** A tick's text: in full under ten thousand, compact on an axis that reaches it. */
export function tickLabel(value: number, ceiling: number): string {
	return ceiling >= 10_000
		? new Intl.NumberFormat('en', { notation: 'compact' }).format(value)
		: value.toLocaleString('en');
}

/** A column's outline: square at the baseline, its data end rounded when it is the top. */
export function columnPath(
	x: number,
	top: number,
	width: number,
	height: number,
	rounded: boolean
): string {
	if (height <= 0 || width <= 0) return '';
	const r = rounded ? Math.min(4, width / 2, height) : 0;
	const bottom = top + height;

	return [
		`M ${x} ${bottom}`,
		`V ${top + r}`,
		r ? `Q ${x} ${top} ${x + r} ${top}` : '',
		`H ${x + width - r}`,
		r ? `Q ${x + width} ${top} ${x + width} ${top + r}` : '',
		`V ${bottom}`,
		'Z'
	]
		.filter(Boolean)
		.join(' ');
}
