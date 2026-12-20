import { fail, redirect } from '@sveltejs/kit';
import { api, ApiError } from '#lib/server/api.js';
import type { Actions, PageServerLoad } from './$types';

type Note = { text: string; created_at?: string; createdAt?: string };

/** The person's notes, kept by the protected API (notes.read, notes.write). */
export const load: PageServerLoad = async ({ locals }) => {
	if (!locals.session) redirect(303, '/');
	const { notes } = await api<{ notes: Note[] }>(locals.session.accessToken, '/api/notes');
	return { notes };
};

export const actions: Actions = {
	add: async ({ request, locals }) => {
		const text = String((await request.formData()).get('text') ?? '').trim();
		if (!text) return fail(400, { error: 'Write something first.' });
		try {
			await api(locals.session?.accessToken, '/api/notes', { method: 'POST', body: { text } });
		} catch (e: unknown) {
			if (e instanceof ApiError) return fail(e.status, { error: e.message });
			throw e;
		}
	}
};
