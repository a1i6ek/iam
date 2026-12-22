import * as client from 'openid-client';
import { API_AUDIENCE, IAM_CLIENT_ID, IAM_CLIENT_SECRET, IAM_ISSUER } from '$app/env/private';

/**
 * What the app asks for: who the person is (openid profile email phone), their
 * roles (roles), and the API's permissions. The API enforces roles, so a token
 * carries only the permissions the person's roles grant: asking is not getting.
 */
export const SCOPE =
	'openid profile email phone roles notes.read notes.write notes.manage my.read my.write';

/** The path IAM sends a sign-in back to, registered as the application's callback URL. */
export const CALLBACK_PATH = '/auth/callback';

let configuration: Promise<client.Configuration> | undefined;

/**
 * IAM's endpoints and keys, from its discovery document, read once. The client
 * proves itself with its secret (client_secret_basic). Plain http is allowed
 * only for an issuer on this machine, in development.
 */
export function oidc(): Promise<client.Configuration> {
	configuration ??= (async () => {
		const issuer = new URL(IAM_ISSUER);
		const local =
			issuer.protocol === 'http:' && ['localhost', '127.0.0.1'].includes(issuer.hostname);
		return client.discovery(
			issuer,
			IAM_CLIENT_ID,
			undefined,
			client.ClientSecretBasic(IAM_CLIENT_SECRET),
			local ? { execute: [client.allowInsecureRequests] } : undefined
		);
	})().catch((error) => {
		configuration = undefined;
		throw error;
	});
	return configuration;
}

/**
 * The one other origin this app sends the browser to: IAM's, for sign-in and
 * logout. SvelteKit refuses a redirect elsewhere unless it is named.
 */
export const ISSUER_ORIGIN = new URL(IAM_ISSUER).origin;

/** The token is for this API: its identifier as resource (RFC 8707), every request. */
export const resource = () => ({ resource: API_AUDIENCE });
