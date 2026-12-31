import { applicationsApi, rolesApi, ssoApi, type Application, type Role } from '#lib/api/index.js';
import { fromApi, requirePermission } from '#lib/api/load.js';
import { ssoTabs, type SSOTab } from '#lib/components/sso/form.svelte.js';
import { canAnywhere } from '#lib/permissions.js';
import { APPLICATION_CHOICES_LIMIT, ROLE_CHOICES_LIMIT } from '#lib/query/index.js';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ fetch, params, parent, url }) => {
	const { admin } = await parent();
	requirePermission(admin, 'sso.read');

	const canReadApplications = canAnywhere(admin, 'applications.read');
	const canReadRoles = canReadApplications || canAnywhere(admin, 'users.read');

	const [{ connection }, roles, applications] = await Promise.all([
		fromApi(ssoApi.get(params.id, fetch)),
		canReadRoles
			? fromApi(rolesApi.list({ limit: ROLE_CHOICES_LIMIT }, fetch)).then((page) => page.roles)
			: ([] as Role[]),
		canReadApplications
			? fromApi(applicationsApi.list({ limit: APPLICATION_CHOICES_LIMIT }, fetch)).then(
					(page) => page.applications
				)
			: ([] as Application[])
	]);

	const asked = url.searchParams.get('tab') as SSOTab | null;
	const tab: SSOTab = asked && ssoTabs.includes(asked) ? asked : 'overview';

	return { connection, roles, canReadRoles, applications, canReadApplications, tab };
};
