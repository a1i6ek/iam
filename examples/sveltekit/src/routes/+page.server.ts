import * as client from 'openid-client';
import { ApiError, PERMISSIONS, whoAmI } from '#lib/server/api.js';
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
		whoAmI(session.accessToken).catch((e: Error) => ({
			error: e instanceof ApiError ? `${e.status}: ${e.message}` : e.message
		}))
	]);
	// The permissions come from the API's view of the token, which is what it
	// checks; the page only shows them.
	const caller = 'token' in seenByApi ? seenByApi.token : undefined;
	const permissions = PERMISSIONS.map(([scope, what]) => ({
		scope,
		what,
		held: caller?.scopes.includes(scope) ?? false
	}));
	return {
		signedIn: true as const,
		idToken: session.user,
		userinfo,
		seenByApi,
		roles: caller?.roles ?? [],
		permissions
	};
};
