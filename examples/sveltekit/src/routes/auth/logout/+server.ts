import { redirect } from '@sveltejs/kit';
import * as client from 'openid-client';
import { ISSUER_ORIGIN, oidc } from '#lib/server/oidc.js';
import { clearSession } from '#lib/server/session.js';
import type { RequestHandler } from './$types';

/**
 * Signs out here and at IAM: its logout ends the browser's session there, and
 * the refresh tokens issued in it, then comes back to the registered address.
 * A POST, so another site cannot sign the person out with a link.
 */
export const POST: RequestHandler = async ({ url, cookies, locals }) => {
	const idToken = locals.session?.idToken;
	clearSession(cookies);
	if (!idToken) redirect(303, '/');

	const logout = client.buildEndSessionUrl(await oidc(), {
		id_token_hint: idToken,
		post_logout_redirect_uri: `${url.origin}/`
	});
	redirect(303, logout.href, { external: [ISSUER_ORIGIN] });
};
