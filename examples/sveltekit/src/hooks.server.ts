import type { Handle } from '@sveltejs/kit/hooks';
import * as client from 'openid-client';
import { oidc } from '#lib/server/oidc.js';
import { clearSession, readSession, writeSession, type Session } from '#lib/server/session.js';

// Refreshed this long before the access token runs out.
const EARLY_SECONDS = 30;

/**
 * Reads the session on every request, and refreshes its access token when it
 * is about to run out. IAM rotates the refresh token on every use, so the new
 * one is written back. A refused refresh (the person signed out elsewhere, or
 * an administrator ended the session) signs them out here too.
 */
export const handle: Handle = async ({ event, resolve }) => {
	let session = await readSession(event.cookies);

	if (session && session.expiresAt - EARLY_SECONDS < Date.now() / 1000) {
		session = session.refreshToken ? await refresh(session) : null;
		if (session) await writeSession(event.cookies, session);
		else clearSession(event.cookies);
	}

	event.locals.session = session;
	return resolve(event);
};

async function refresh(session: Session): Promise<Session | null> {
	try {
		const tokens = await client.refreshTokenGrant(await oidc(), session.refreshToken!);
		return {
			...session,
			accessToken: tokens.access_token,
			refreshToken: tokens.refresh_token ?? session.refreshToken,
			idToken: tokens.id_token ?? session.idToken,
			expiresAt: Math.floor(Date.now() / 1000) + (tokens.expiresIn() ?? 0)
		};
	} catch (error) {
		if (error instanceof client.ResponseBodyError) return null;
		throw error;
	}
}
