import { describe, expect, it } from 'vitest';
import { shortId } from './cells';

describe('a table cell', () => {
	it('shortens an ID to eight characters, without its dashes', () => {
		expect(shortId('0b9f1c2e-4a5d-4e6f-8a7b-9c0d1e2f3a4b')).toBe('0b9f1c2e');
	});
});
