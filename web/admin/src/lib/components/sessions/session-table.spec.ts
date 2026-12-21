// @vitest-environment jsdom
import { flushSync, mount, unmount } from 'svelte';
import { afterEach, describe, expect, it } from 'vitest';
import type { UserSessionRecord } from '#lib/api/index.js';
// Stands in for matchMedia and ResizeObserver, which jsdom lacks, before the table loads.
import '#lib/testing/a11y.js';
import SessionTable from './SessionTable.svelte';

let mounted: Record<string, unknown> | undefined;

afterEach(() => {
	if (mounted) unmount(mounted);
	mounted = undefined;
	document.body.innerHTML = '';
});

function session(user: UserSessionRecord['user']): UserSessionRecord {
	return {
		id: `s-${user.id}`,
		ip: '203.0.113.7',
		user_agent: '',
		signed_in_at: '2026-12-01T09:00:00Z',
		expires_at: '2026-12-31T09:00:00Z',
		provider: null,
		user
	};
}

function userCell(user: UserSessionRecord['user']): string {
	mounted = mount(SessionTable, {
		target: document.body,
		props: { sessions: [session(user)], empty: 'None.', onUser: () => {} }
	});
	flushSync();
	return document.querySelector('tbody td')?.textContent?.replace(/\s+/g, ' ').trim() ?? '';
}

describe('the sessions table', () => {
	it.each([
		[
			'a name, with the address under it',
			{ id: 'u1', email: 'ada@example.com', identifier: 'ada@example.com', name: 'Ada Lovelace' },
			'Ada Lovelace ada@example.com'
		],
		[
			'the number of a person with no address or name',
			{ id: 'u2', email: '', identifier: '+996555123456', name: '' },
			'+996555123456'
		],
		[
			'the @username of a person with neither',
			{ id: 'u3', email: '', identifier: '@ada', name: '' },
			'@ada'
		]
	])('names a session by %s', (_case, user, shown) => {
		expect(userCell(user)).toBe(shown);
	});
});
