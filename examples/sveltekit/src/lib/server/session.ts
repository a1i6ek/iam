import type { Cookies } from '@sveltejs/kit';
import { EncryptJWT, jwtDecrypt } from 'jose';
import { SESSION_SECRET } from '$app/env/private';

/** The tokens one sign-in holds, sealed in a cookie: the browser never reads them. */
export type Session = {
	accessToken: string;
	refreshToken?: string;
	/** Kept to name the session when signing out (id_token_hint). */
	idToken: string;
	/** When the access token stops working, in seconds since the epoch. */
	expiresAt: number;
	/** The ID token's claims: who signed in. */
	user: { sub: string; name?: string; email?: string; preferred_username?: string };
};

/** A sign-in on its way, until IAM sends the person back. */
export type Pending = { state: string; nonce: string; verifier: string };

const SESSION = 'session';
const PENDING = 'sign_in';

const key = (() => {
	const bytes = Buffer.from(SESSION_SECRET, 'base64');
	if (bytes.length !== 32) throw new Error('SESSION_SECRET must be 32 random bytes, base64');
	return new Uint8Array(bytes);
})();

async function seal(value: object, seconds: number): Promise<string> {
	return new EncryptJWT({ value })
		.setProtectedHeader({ alg: 'dir', enc: 'A256GCM' })
		.setIssuedAt()
		.setExpirationTime(`${seconds}s`)
		.encrypt(key);
}

async function open<T>(sealed: string | undefined): Promise<T | null> {
	if (!sealed) return null;
	try {
		const { payload } = await jwtDecrypt(sealed, key);
		return payload.value as T;
	} catch {
		return null;
	}
}

// The cookie lasts as long as the refresh token may: IAM ends the session
// itself, and a refresh then fails and signs the person out here.
const SESSION_SECONDS = 180 * 24 * 60 * 60;

export const readSession = (cookies: Cookies) => open<Session>(cookies.get(SESSION));

export async function writeSession(cookies: Cookies, session: Session) {
	cookies.set(SESSION, await seal(session, SESSION_SECONDS), {
		path: '/',
		httpOnly: true,
		sameSite: 'lax',
		maxAge: SESSION_SECONDS
	});
}

export const clearSession = (cookies: Cookies) => cookies.delete(SESSION, { path: '/' });

export async function writePending(cookies: Cookies, pending: Pending) {
	cookies.set(PENDING, await seal(pending, 600), {
		path: '/auth/callback',
		httpOnly: true,
		sameSite: 'lax',
		maxAge: 600
	});
}

export async function takePending(cookies: Cookies): Promise<Pending | null> {
	const pending = await open<Pending>(cookies.get(PENDING));
	cookies.delete(PENDING, { path: '/auth/callback' });
	return pending;
}
