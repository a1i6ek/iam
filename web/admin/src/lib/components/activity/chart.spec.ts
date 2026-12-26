import { describe, expect, it } from 'vitest';
import { columnPath, countAxis, tickLabel } from './chart';

describe('the axis of a count', () => {
	it.each([
		['nothing at all', 0, [0, 1, 2, 3, 4]],
		['a handful', 3, [0, 1, 2, 3, 4]],
		['just over a step', 6, [0, 2, 4, 6, 8]],
		['tens', 37, [0, 10, 20, 30, 40]],
		['a round hundred', 100, [0, 50, 100, 150, 200]],
		['thousands', 4321, [0, 2000, 4000, 6000, 8000]]
	])('steps evenly from zero past %s', (_case, most, ticks) => {
		expect(countAxis(most)).toEqual(ticks);
	});

	it.each([1, 7, 99, 1234, 98765])('always reaches %s', (most) => {
		const ticks = countAxis(most);
		expect(ticks.at(-1)).toBeGreaterThanOrEqual(most);
		expect(ticks[0]).toBe(0);
	});
});

describe('a tick label', () => {
	it.each([
		['in full under ten thousand', 2000, 8000, '2,000'],
		['compact on an axis that reaches it', 20000, 40000, '20K']
	])('is written %s', (_case, value, ceiling, label) => {
		expect(tickLabel(value, ceiling)).toBe(label);
	});
});

describe('a column', () => {
	it('is square at the baseline and rounded at its data end', () => {
		expect(columnPath(10, 20, 24, 80, true)).toBe(
			'M 10 100 V 24 Q 10 20 14 20 H 30 Q 34 20 34 24 V 100 Z'
		);
	});

	it('is square at both ends below another part', () => {
		expect(columnPath(10, 20, 24, 80, false)).toBe('M 10 100 V 20 H 34 V 100 Z');
	});

	it('rounds no more than it is tall', () => {
		expect(columnPath(0, 0, 24, 2, true)).toContain('Q 0 0 2 0');
	});

	it.each([
		['no height', 0, 10],
		['no width', 10, 0]
	])('draws nothing with %s', (_case, height, width) => {
		expect(columnPath(0, 0, width, height, true)).toBe('');
	});
});
