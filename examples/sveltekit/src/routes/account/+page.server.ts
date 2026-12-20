import { fail, redirect } from '@sveltejs/kit';
import { api, ApiError } from '#lib/server/api.js';
import type { Actions, PageServerLoad } from './$types';

type User = {
	email: string;
	phone: string;
	first_name: string;
	last_name: string;
	username: string;
};
type Session = {
	id: string;
	current: boolean;
	ip: string;
	user_agent: string;
	signed_in_at: string;
	last_used_at: string;
};

/**
 * The person's IAM account, through the protected API, which passes these on
 * to IAM's My API (my.read to look, my.write to change).
 */
export const load: PageServerLoad = async ({ locals }) => {
	if (!locals.session) redirect(303, '/');
	const token = locals.session.accessToken;
	const [{ user }, { sessions }] = await Promise.all([
		api<{ user: User }>(token, '/api/account'),
		api<{ sessions: Session[] }>(token, '/api/account/sessions')
	]);
	return { user, sessions };
};

async function attempt(work: () => Promise<unknown>) {
	try {
		await work();
	} catch (e: unknown) {
		if (e instanceof ApiError) return fail(e.status, { error: e.message });
		throw e;
	}
}

export const actions: Actions = {
	rename: async ({ request, locals }) => {
		const form = await request.formData();
		return attempt(() =>
			api(locals.session?.accessToken, '/api/account', {
				method: 'PATCH',
				body: {
					first_name: String(form.get('first_name') ?? ''),
					last_name: String(form.get('last_name') ?? '')
				}
			})
		);
	},
	endSession: async ({ request, locals }) => {
		const id = String((await request.formData()).get('id') ?? '');
		return attempt(() =>
			api(locals.session?.accessToken, `/api/account/sessions/${encodeURIComponent(id)}`, {
				method: 'DELETE'
			})
		);
	}
};
