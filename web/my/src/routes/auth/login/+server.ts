import { redirect } from '@sveltejs/kit';
import { COOKIES } from '#lib/brand.js';
import { ISSUER_ORIGIN, authorizeURL, newPending } from '#lib/server/oidc.js';
import { writePending } from '#lib/server/session.js';
import { readChoice } from '#lib/utils/cookies.js';
import { safeNext } from '#lib/utils/next.js';
import type { RequestHandler } from './$types';

export const GET: RequestHandler = ({ cookies, url }) => {
	const pending = newPending(safeNext(url.searchParams.get('next')));
	writePending(cookies, url, pending);

	redirect(
		303,
		authorizeURL(pending, url.origin, {
			language: readChoice(cookies, COOKIES.language, url),
			prompt: url.searchParams.get('prompt') === 'login' ? 'login' : undefined
		}),
		{ external: [ISSUER_ORIGIN] }
	);
};
