import { error } from '@sveltejs/kit';
import { API_URL } from '$app/env/private';

/** A problem the API answered with. */
export class ApiError extends Error {
	constructor(
		readonly status: number,
		readonly body: { error?: string; code?: string; detail?: string }
	) {
		super(body.detail ?? body.error ?? `the API answered ${status}`);
	}
}

/**
 * Calls the protected API for the person, from this server, with their access
 * token: the browser never holds it.
 */
export async function api<T>(
	accessToken: string | undefined,
	path: string,
	init: { method?: string; body?: unknown } = {}
): Promise<T> {
	if (!accessToken) error(401, 'Sign in first');
	const response = await fetch(new URL(path, API_URL), {
		method: init.method ?? 'GET',
		headers: {
			Authorization: `Bearer ${accessToken}`,
			Accept: 'application/json',
			...(init.body === undefined ? {} : { 'Content-Type': 'application/json' })
		},
		body: init.body === undefined ? undefined : JSON.stringify(init.body),
		signal: AbortSignal.timeout(10_000)
	});
	if (response.status === 204) return undefined as T;
	const body = await response.json().catch(() => ({}));
	if (!response.ok) throw new ApiError(response.status, body);
	return body as T;
}

/** Who the API sees: the access token's subject, permissions (scopes) and roles. */
export type Caller = { sub: string; client_id: string; scopes: string[]; roles: string[] };

/** GET /api/me: the caller, and IAM's userinfo for them. */
export const whoAmI = (accessToken: string | undefined) =>
	api<{ token: Caller; userinfo?: Record<string, unknown> }>(accessToken, '/api/me');

/** The permissions the examples' API knows, in words. */
export const PERMISSIONS = [
	['notes.read', 'See your notes'],
	['notes.write', 'Add and delete your notes'],
	['notes.manage', "See and delete everyone's notes"],
	['my.read', 'See your account'],
	['my.write', 'Change your account']
] as const;
