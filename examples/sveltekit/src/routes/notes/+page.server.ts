import { fail, redirect } from '@sveltejs/kit';
import { api, ApiError, whoAmI } from '#lib/server/api.js';
import type { Actions, PageServerLoad } from './$types';

type Note = { id: string; owner: string; text: string; created_at?: string; createdAt?: string };

/**
 * The person's notes (notes.read), or everyone's for a moderator
 * (notes.manage). The page shows what the token allows; the API decides.
 */
export const load: PageServerLoad = async ({ locals }) => {
	if (!locals.session) redirect(303, '/');
	const token = locals.session.accessToken;
	const { token: caller } = await whoAmI(token);
	const moderator = caller.scopes.includes('notes.manage');
	const { notes } = await api<{ notes: Note[] }>(
		token,
		moderator ? '/api/admin/notes' : '/api/notes'
	);
	return { notes, moderator, subject: caller.sub };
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
	add: async ({ request, locals }) => {
		const text = String((await request.formData()).get('text') ?? '').trim();
		if (!text) return fail(400, { error: 'Write something first.' });
		return attempt(() =>
			api(locals.session?.accessToken, '/api/notes', { method: 'POST', body: { text } })
		);
	},
	/** Its author may (notes.write); anyone else needs notes.manage, which the API checks. */
	delete: async ({ request, locals }) => {
		const id = String((await request.formData()).get('id') ?? '');
		return attempt(() =>
			api(locals.session?.accessToken, `/api/notes/${encodeURIComponent(id)}`, { method: 'DELETE' })
		);
	}
};
