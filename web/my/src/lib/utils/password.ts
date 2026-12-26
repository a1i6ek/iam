import { LIMITS } from '#lib/constants.js';

export function longEnough(password: string): boolean {
	return [...password].length >= LIMITS.passwordMin;
}

export function newPasswordReady(password: string, confirm: string): boolean {
	return longEnough(password) && confirm === password;
}
