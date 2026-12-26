import type { SSOConnection } from '#lib/api/index.js';

const EXPIRY_WARNING = 30 * 24 * 3600 * 1000;

export function certificateExpiring(
	connection: SSOConnection | null,
	now: Date = new Date()
): Date | null {
	const expires = connection?.identity_provider?.certificate_expires;
	if (!expires) return null;

	const when = new Date(expires);
	return when.getTime() - now.getTime() < EXPIRY_WARNING ? when : null;
}
