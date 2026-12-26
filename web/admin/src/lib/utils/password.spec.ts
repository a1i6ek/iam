import { describe, expect, it } from 'vitest';
import { longEnoughForAdmin } from './password';

describe('longEnoughForAdmin', () => {
	it.each([
		['thirteen ASCII characters', 'abcdefghijklm', false],
		['fourteen ASCII characters', 'abcdefghijklmn', true],
		['seven emoji', '🔑'.repeat(7), false],
		['fourteen emoji', '🔑'.repeat(14), true]
	])('%s', (_, password, expected) => expect(longEnoughForAdmin(password)).toBe(expected));
});
