export const MIN_ADMIN_PASSWORD = 14;
export const MIN_USER_PASSWORD = 12;

export const ADMIN_DEPENDENCY = 'app:admin';

export const ORGANIZATION_LOGO = {
	maxBytes: 512 * 1024,
	types: ['image/png', 'image/jpeg'],
	accept: 'image/png,image/jpeg,.png,.jpg,.jpeg'
} as const;
