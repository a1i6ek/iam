import { resolve } from '$app/paths';
import type { ActivityTarget } from '#lib/api/index.js';

export function targetHref(target: ActivityTarget | null | undefined): string | null {
	if (!target?.name) return null;

	const search = (base: string) => `${base}?search=${encodeURIComponent(target.name ?? '')}`;

	switch (target.type) {
		case 'api':
			return resolve('/(panel)/apis/[id]', { id: target.id });
		case 'login_flow':
			return resolve('/(panel)/flows/[id]', { id: target.id });
		case 'user':
			return search(resolve('/(panel)/users'));
		case 'application':
			return search(resolve('/(panel)/applications'));
		case 'admin_user':
			return search(resolve('/(panel)/admins'));
		default:
			return null;
	}
}
