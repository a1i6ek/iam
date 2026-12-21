import { describe, expect, it } from 'vitest';
import { firstFew, shortId } from './table';

describe('a table cell', () => {
	it.each([
		[[], [], []],
		[['a'], ['a'], []],
		[['a', 'b'], ['a', 'b'], []],
		[
			['a', 'b', 'c', 'd'],
			['a', 'b'],
			['c', 'd']
		]
	])('shows two of %j and counts the rest', (items, shown, more) => {
		expect(firstFew(items)).toEqual({ shown, more });
	});

	it('shortens an ID to eight characters, without its dashes', () => {
		expect(shortId('0b9f1c2e-4a5d-4e6f-8a7b-9c0d1e2f3a4b')).toBe('0b9f1c2e');
	});
});
