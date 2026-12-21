import type { UserRecord } from '#lib/api/index.js';
import { identifierOf } from '#lib/utils/format.js';

/** The name people go by, else the address or number they sign in with. */
export function nameOf(user: UserRecord): string {
	const name = [user.first_name, user.last_name]
		.map((part) => part.trim())
		.filter(Boolean)
		.join(' ');
	return name || identifierOf(user);
}
