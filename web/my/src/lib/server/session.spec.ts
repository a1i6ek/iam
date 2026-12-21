import type { Cookies } from '@sveltejs/kit';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { COOKIES } from '#lib/brand.js';

vi.mock('$app/env/private', () => ({ MY_SESSION_KEY: Buffer.alloc(32, 7).toString('base64') }));

const refresh = vi.fn();
vi.mock('./oidc', () => ({ refresh, SignedOut: class extends Error {} }));

const { freshTokens, readTokens, sessionCookie, sessionSetCookie, writeTokens } =
	await import('./session');

const url = new URL('http://my.test/api/v1/my/me');
const name = COOKIES.session;

/** SvelteKit's cookies as a request sees them: what it came with, then what it set. */
function jar(start: Record<string, string> = {}): Cookies {
	const values = new Map(Object.entries(start));
	return {
		get: (key: string) => values.get(key),
		set: (key: string, value: string) => void values.set(key, value),
		delete: (key: string) => void values.delete(key),
		serialize: (key: string, value: string, options: { maxAge?: number }) =>
			`${key}=${value}; Max-Age=${options.maxAge}`
	} as unknown as Cookies;
}

const tokens = (access: string) => ({
	access,
	refresh: `refresh-of-${access}`,
	idToken: '',
	expiresAt: Date.now() + 300_000
});

afterEach(() => refresh.mockReset());

describe('sessionSetCookie', () => {
	const tests: {
		name: string;
		change: (cookies: Cookies) => void;
		want: RegExp | null;
	}[] = [
		{ name: 'is nothing for a session left alone', change: () => {}, want: null },
		{
			name: 'keeps a renewed session for as long as a session lasts',
			change: (cookies) => writeTokens(cookies, url, tokens('new')),
			want: new RegExp(`^${name}=.+; Max-Age=2592000$`)
		},
		{
			name: 'ends a session the server ended',
			change: (cookies) => cookies.delete(name, { path: '/' }),
			want: new RegExp(`^${name}=; Max-Age=0$`)
		}
	];

	for (const { name: test, change, want } of tests) {
		it(test, () => {
			const cookies = jar();
			writeTokens(cookies, url, tokens('old'));
			const before = sessionCookie(cookies, url);

			change(cookies);

			const header = sessionSetCookie(cookies, url, before);
			if (want === null) expect(header).toBeNull();
			else expect(header).toMatch(want);
		});
	}

	// The bug this exists for: a call made after the access token ended renews
	// it, and the browser must get the refresh token that replaced its own.
	it('carries the tokens a refresh on the way renewed', async () => {
		const cookies = jar();
		writeTokens(cookies, url, { ...tokens('old'), expiresAt: Date.now() - 1 });
		const before = sessionCookie(cookies, url);
		refresh.mockResolvedValue(tokens('new'));

		await freshTokens({ cookies, url, getClientAddress: () => '192.0.2.1' });

		const header = sessionSetCookie(cookies, url, before) ?? '';
		const sent = header.slice(name.length + 1).split(';')[0];
		expect(readTokens(jar({ [name]: sent }), url)?.refresh).toBe('refresh-of-new');
	});
});
