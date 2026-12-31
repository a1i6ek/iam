import { queryOptions } from '@tanstack/svelte-query';

import { ssoApi, type SSOConnection } from '#lib/api/index.js';
import { keys } from './keys';

export function ssoOptions(initial: { connections: SSOConnection[] }) {
	return queryOptions({
		queryKey: keys.sso.list,
		queryFn: () => ssoApi.list(),
		initialData: initial
	});
}

export function ssoConnectionOptions(initial: SSOConnection) {
	return queryOptions({
		queryKey: keys.sso.one(initial.id),
		queryFn: async () => (await ssoApi.get(initial.id)).connection,
		initialData: initial
	});
}
