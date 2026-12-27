import { error } from '@sveltejs/kit';
import type { PageLoad } from './$types';

/** The design system's gallery (web/ui), in development only: a build has
 *  neither the page nor its code. */
export const load: PageLoad = async () => {
	const gallery = import.meta.env.DEV ? await import('#lib/ui/Gallery.svelte') : null;
	if (!gallery) error(404);

	return { Gallery: gallery.default };
};
