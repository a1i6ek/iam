import { isRedirect } from '@sveltejs/kit';
import { account } from '#lib/api/index.js';
import { asUser } from '#lib/session.js';
import type { PageLoad } from './$types';

async function orNull<T>(read: Promise<T>): Promise<T | null> {
	try {
		return await read;
	} catch (err) {
		if (isRedirect(err)) throw err;
		return null;
	}
}

export const load: PageLoad = async ({ fetch, url }) => {
	const [twoStep, connections] = await Promise.all([
		orNull(asUser(() => account.twoStep(fetch), url).then((body) => body.two_step)),
		orNull(asUser(() => account.connections(fetch), url).then((body) => body.connections))
	]);

	return { twoStep, connections: connections ?? [] };
};
