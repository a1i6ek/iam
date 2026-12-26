import { error, redirect } from '@sveltejs/kit';
import { ApiError, account, type User } from '#lib/api/index.js';

/** Who is signed in, asked of the my API: the tokens are this app's server's, so only the
 *  answer to /my/me can say whether there is a session. */
export async function currentUser(fetch: typeof globalThis.fetch): Promise<User | null> {
	try {
		return (await account.me(fetch)).user;
	} catch (err) {
		if (err instanceof ApiError && err.status === 401) return null;
		// The API unreachable or failing is an error page, not a crash: the
		// page cannot say who is signed in, so it does not guess.
		if (err instanceof ApiError && (err.status === 0 || err.status >= 500)) {
			error(err.status === 0 ? 503 : err.status, err.message);
		}
		throw err;
	}
}

export async function requireUser(fetch: typeof globalThis.fetch, url: URL): Promise<User> {
	const user = await currentUser(fetch);
	if (!user) toSignIn(url);

	return user;
}

export async function asUser<T>(call: () => Promise<T>, url: URL): Promise<T> {
	try {
		return await call();
	} catch (err) {
		if (err instanceof ApiError && err.status === 401) toSignIn(url);
		throw err;
	}
}

function signInHref(path: string): string {
	return `/auth/login?next=${encodeURIComponent(path)}`;
}

function toSignIn(url: URL): never {
	redirect(303, signInHref(url.pathname + url.search));
}
