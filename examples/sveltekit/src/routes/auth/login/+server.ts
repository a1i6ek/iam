import { redirect } from '@sveltejs/kit';
import * as client from 'openid-client';
import { CALLBACK_PATH, ISSUER_ORIGIN, SCOPE, oidc, resource } from '#lib/server/oidc.js';
import { writePending } from '#lib/server/session.js';
import type { RequestHandler } from './$types';

/** Sends the person to IAM's sign-in pages: the authorization code flow, with PKCE. */
export const GET: RequestHandler = async ({ url, cookies }) => {
	const config = await oidc();
	const verifier = client.randomPKCECodeVerifier();
	const pending = { verifier, state: client.randomState(), nonce: client.randomNonce() };
	await writePending(cookies, pending);

	const authorize = client.buildAuthorizationUrl(config, {
		redirect_uri: url.origin + CALLBACK_PATH,
		scope: SCOPE,
		...resource(),
		code_challenge: await client.calculatePKCECodeChallenge(verifier),
		code_challenge_method: 'S256',
		state: pending.state,
		nonce: pending.nonce
	});
	redirect(303, authorize.href, { external: [ISSUER_ORIGIN] });
};
