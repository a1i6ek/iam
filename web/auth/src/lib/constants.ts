export const ONE_YEAR = 60 * 60 * 24 * 365;

export const LIMITS = {
	name: 100,
	email: 255,
	phone: 32,
	identifier: 255,
	code: 16,
	passwordMin: 12,
	passwordMax: 128
} as const;
