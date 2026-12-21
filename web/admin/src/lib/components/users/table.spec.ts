import { describe, expect, it } from 'vitest';
import type { UserRecord } from '#lib/api/index.js';
import { nameOf } from './table';

function user(fields: Partial<UserRecord>): UserRecord {
	return {
		email: '',
		phone: '',
		username: '',
		first_name: '',
		last_name: '',
		...fields
	} as UserRecord;
}

describe('the users table', () => {
	it.each([
		['the whole name', user({ first_name: 'Ada', last_name: 'Lovelace' }), 'Ada Lovelace'],
		['a first name alone', user({ first_name: ' Ada ' }), 'Ada'],
		[
			'the address, with no name',
			user({ email: 'ada@example.com', username: 'ada' }),
			'ada@example.com'
		],
		[
			'the number, with no name or address',
			user({ phone: '+996555123456', username: 'u1' }),
			'+996555123456'
		]
	])('names a user by %s', (_case, record, name) => {
		expect(nameOf(record)).toBe(name);
	});
});
