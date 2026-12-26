import { redirect } from '@sveltejs/kit';
import { MY_URL } from '$app/env/private';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = () => {
	redirect(303, MY_URL, { external: [new URL(MY_URL).origin] });
};
