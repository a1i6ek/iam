import { MIN_ADMIN_PASSWORD } from '#lib/constants.js';

export function longEnoughForAdmin(password: string): boolean {
	return [...password].length >= MIN_ADMIN_PASSWORD;
}
