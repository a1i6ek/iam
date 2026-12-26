import type { UserRecord } from '#lib/api/index.js';
import { identifierOf } from '#lib/utils/format.js';

export function nameOf(user: UserRecord): string {
	const name = [user.first_name, user.last_name]
		.map((part) => part.trim())
		.filter(Boolean)
		.join(' ');
	return name || identifierOf(user);
}
