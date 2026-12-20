import * as client from 'openid-client';
import { api, ApiError } from '#lib/server/api.js';
import { oidc } from '#lib/server/oidc.js';
import type { PageServerLoad } from './$types';

/** Who signed in, three ways: the ID token, IAM's userinfo, and what the API sees. */
export const load: PageServerLoad = async ({ locals }) => {
	const session = locals.session;
	if (!session) return { signedIn: false as const };

	const [userinfo, seenByApi] = await Promise.all([
		client.fetchUserInfo(await oidc(), session.accessToken, session.user.sub).catch((e: Error) => ({
			error: e.message
		})),
		api<unknown>(session.accessToken, '/api/me').catch((e: Error) => ({
			error: e instanceof ApiError ? `${e.status}: ${e.message}` : e.message
		}))
	]);
	return { signedIn: true as const, idToken: session.user, userinfo, seenByApi };
};
