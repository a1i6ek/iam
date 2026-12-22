import { fail, redirect } from '@sveltejs/kit';
import { api, ApiError } from '#lib/server/api.js';
import { clearSession } from '#lib/server/session.js';
import type { Actions, PageServerLoad } from './$types';

type User = {
	email: string;
	phone: string;
	first_name: string;
	last_name: string;
	username: string;
	has_password: boolean;
	/** Set once deletion was asked for: the account goes after it. */
	delete_after: string | null;
};
type Session = {
	id: string;
	current: boolean;
	ip: string;
	user_agent: string;
	signed_in_at: string;
	last_used_at: string;
};
type Connection = { provider: string; kind: string; email: string; connected_at: string };
type Application = { client_id: string; name: string; scopes: string[]; last_used_at: string };

/**
 * The person's IAM account, through the protected API, which passes these on
 * to IAM's My API (my.read to look, my.write to change). The app never calls
 * IAM's My API itself.
 */
export const load: PageServerLoad = async ({ locals }) => {
	if (!locals.session) redirect(303, '/');
	const token = locals.session.accessToken;
	const [{ user }, { sessions }, { connections }, { applications }] = await Promise.all([
		api<{ user: User }>(token, '/api/account'),
		api<{ sessions: Session[] }>(token, '/api/account/sessions'),
		api<{ connections: Connection[] }>(token, '/api/account/connections'),
		api<{ applications: Application[] }>(token, '/api/account/applications')
	]);
	return { user, sessions, connections, applications };
};

/** Runs a change, answering IAM's own sentence when it refuses. */
async function attempt(done: string, work: () => Promise<unknown>) {
	try {
		await work();
		return { done };
	} catch (e: unknown) {
		if (e instanceof ApiError) return fail(e.status, { error: e.message });
		throw e;
	}
}

const field = (form: FormData, name: string) => String(form.get(name) ?? '');

export const actions: Actions = {
	rename: async ({ request, locals }) => {
		const form = await request.formData();
		return attempt('Saved.', () =>
			api(locals.session?.accessToken, '/api/account', {
				method: 'PATCH',
				body: { first_name: field(form, 'first_name'), last_name: field(form, 'last_name') }
			})
		);
	},
	/**
	 * A new password ends every refresh token of the account, this app's too:
	 * its tokens are dropped and the person signs in again (IAM's own browser
	 * session is kept, so that takes a click).
	 */
	password: async ({ request, locals, cookies }) => {
		const form = await request.formData();
		const changed = await attempt('Password changed.', () =>
			api(locals.session?.accessToken, '/api/account/password', {
				method: 'POST',
				body: {
					current_password: field(form, 'current_password'),
					new_password: field(form, 'new_password')
				}
			})
		);
		if ('done' in changed) {
			clearSession(cookies);
			redirect(303, '/');
		}
		return changed;
	},
	endSession: async ({ request, locals }) => {
		const id = field(await request.formData(), 'id');
		return attempt('Signed out there.', () =>
			api(locals.session?.accessToken, `/api/account/sessions/${encodeURIComponent(id)}`, {
				method: 'DELETE'
			})
		);
	},
	disconnect: async ({ request, locals }) => {
		const clientId = field(await request.formData(), 'client_id');
		return attempt('Access removed.', () =>
			api(
				locals.session?.accessToken,
				`/api/account/applications/${encodeURIComponent(clientId)}`,
				{
					method: 'DELETE'
				}
			)
		);
	},
	/** Deletes the account in a week, unless kept; the password where it has one. */
	delete: async ({ request, locals }) => {
		const form = await request.formData();
		const password = field(form, 'current_password');
		return attempt('Your account will be deleted in a week.', () =>
			api(locals.session?.accessToken, '/api/account', {
				method: 'DELETE',
				body: password ? { current_password: password } : {}
			})
		);
	},
	keep: async ({ locals }) =>
		attempt('Your account stays.', () =>
			api(locals.session?.accessToken, '/api/account/deletion', { method: 'DELETE' })
		)
};
