import { error, redirect } from '@sveltejs/kit';
import * as client from 'openid-client';
import { oidc } from '#lib/server/oidc.js';
import { takePending, writeSession } from '#lib/server/session.js';
import type { RequestHandler } from './$types';

/**
 * IAM sends the person back here with a code. openid-client checks the state,
 * exchanges the code with the PKCE verifier, and verifies the ID token
 * (signature, issuer, audience, nonce) before anything is kept.
 */
export const GET: RequestHandler = async ({ url, cookies }) => {
	const pending = await takePending(cookies);
	if (!pending) error(400, 'This sign-in has expired: start again.');

	let tokens;
	try {
		tokens = await client.authorizationCodeGrant(await oidc(), url, {
			pkceCodeVerifier: pending.verifier,
			expectedState: pending.state,
			expectedNonce: pending.nonce,
			idTokenExpected: true
		});
	} catch (cause) {
		const detail =
			cause instanceof client.AuthorizationResponseError ? cause.error_description : undefined;
		error(400, `Signing in failed${detail ? `: ${detail}` : ''}.`);
	}

	const claims = tokens.claims()!;
	await writeSession(cookies, {
		accessToken: tokens.access_token,
		refreshToken: tokens.refresh_token,
		idToken: tokens.id_token!,
		expiresAt: Math.floor(Date.now() / 1000) + (tokens.expiresIn() ?? 0),
		user: {
			sub: claims.sub,
			name: claims.name as string | undefined,
			email: claims.email as string | undefined,
			preferred_username: claims.preferred_username as string | undefined
		}
	});
	redirect(303, '/');
};
