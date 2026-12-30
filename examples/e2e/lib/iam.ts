import { createHash, randomBytes, randomUUID } from 'node:crypto';
import { code, issuer, mobileApp } from './environment.ts';

export type Tokens = { access_token: string; refresh_token: string; id_token: string; scope: string };

export const everyScope =
	'openid profile email phone roles notes.read notes.write notes.manage my.read my.write';

/** An address nobody has: each test signs in people of its own, so tests never meet. */
export const newEmail = (name = 'ada') => `${name}-${randomUUID().slice(0, 8)}@example.com`;

async function post(path: string, body: object) {
	const response = await fetch(`${issuer}/api/v1/native${path}`, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify(body),
	});
	const answer = await response.json();
	if (!response.ok) throw new Error(`${path}: ${response.status} ${JSON.stringify(answer)}`);
	return answer;
}

/** One call to IAM's token endpoint, as the mobile app: a public client, so no secret. */
export async function token(form: Record<string, string>): Promise<Response> {
	return fetch(`${issuer}/oauth2/token`, {
		method: 'POST',
		body: new URLSearchParams({ client_id: mobileApp.IAM_CLIENT_ID, ...form }),
	});
}

type SignIn = {
	/** With a password; otherwise by a code to the address, which makes a new account. */
	password?: string;
	scope?: string;
	/** The API the token is for; null asks for none. */
	resource?: string | null;
};

/**
 * Signs a person in as the mobile app does: IAM's native sign-in API, then the
 * code exchanged with PKCE. The tests of an API get real tokens from it
 * without a browser.
 */
export async function signIn(email: string, options: SignIn = {}): Promise<Tokens> {
	const verifier = randomBytes(48).toString('base64url');
	const resource = options.resource === undefined ? mobileApp.API_AUDIENCE : options.resource;
	const audience: Record<string, string> = resource ? { resource } : {};

	const { request } = await post('/start', {
		client_id: mobileApp.IAM_CLIENT_ID,
		redirect_uri: mobileApp.IAM_REDIRECT_URI,
		response_type: 'code',
		scope: options.scope ?? everyScope,
		state: randomUUID(),
		nonce: randomUUID(),
		code_challenge: createHash('sha256').update(verifier).digest('base64url'),
		code_challenge_method: 'S256',
		...audience,
	});

	let step;
	if (options.password) {
		step = await post('/password', { request, email, password: options.password });
	} else {
		const sent = await post('/login/start', { request, identifier: email });
		step = await post('/email/code', { handle: sent.code.handle, code, accept_terms: true });
	}
	if (step.status !== 'authorized') throw new Error(`the sign-in stopped at ${JSON.stringify(step)}`);

	const response = await token({
		grant_type: 'authorization_code',
		code: step.code,
		redirect_uri: mobileApp.IAM_REDIRECT_URI,
		code_verifier: verifier,
		...audience,
	});
	const tokens = await response.json();
	if (!response.ok) throw new Error(`the code was refused: ${JSON.stringify(tokens)}`);
	return tokens;
}

/** Trades a refresh token for new tokens, whose permissions are the person's now. */
export async function refresh(tokens: Tokens): Promise<Tokens> {
	const response = await token({ grant_type: 'refresh_token', refresh_token: tokens.refresh_token });
	const answer = await response.json();
	if (!response.ok) throw new Error(`the refresh was refused: ${JSON.stringify(answer)}`);
	return answer;
}

/** A token's claims, unchecked: the APIs do the checking. */
export function claims(jwt: string): Record<string, any> {
	return JSON.parse(Buffer.from(jwt.split('.')[1]!, 'base64url').toString());
}
