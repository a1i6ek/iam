import { requirePermission } from '#lib/api/load.js';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ parent }) => {
	requirePermission((await parent()).admin, 'sso.write');
};
