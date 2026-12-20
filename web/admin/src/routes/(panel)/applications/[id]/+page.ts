import { applicationsApi } from '#lib/api/index.js';
import { fromApi, requireAnywhere } from '#lib/api/load.js';
import type { PageLoad } from './$types';

const tabs = ['overview', 'connect', 'apis', 'settings', 'activity'] as const;

export type ApplicationTab = (typeof tabs)[number];

export const load: PageLoad = async ({ fetch, params, parent, url }) => {
	requireAnywhere((await parent()).admin, 'applications.read');

	const { application } = await fromApi(applicationsApi.get(encodeURIComponent(params.id), fetch));

	// Its credentials are on Connect now: an old link to them still lands there.
	const param = url.searchParams.get('tab');
	const asked = (param === 'credentials' ? 'connect' : param) as ApplicationTab | null;
	const tab: ApplicationTab = asked && tabs.includes(asked) ? asked : 'overview';

	return { application, tab };
};
