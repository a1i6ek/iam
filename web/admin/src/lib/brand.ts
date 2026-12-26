/**
 * The admin panel's brand: its fallback name and mark, its favicon, and every name it builds from the
 * slug. The sign-in pages keep their own (web/auth/src/lib/brand.ts) and the server its own
 * (internal/brand); internal/brand's tests hold the three to the same slug and to the cookie names
 * the server reads back.
 *
 * The header carries the company's logo (BrandLogo: the wordmark, and its "A" alone when the sidebar
 * is folded), and every page title ends with the company's name. The organisation's name and logo,
 * set in Settings, head its emails alone.
 */
import favicon from '#lib/assets/favicon.svg';

export const BRAND = {
	name: 'Admin panel',

	company: 'Avtotet',

	slug: 'iam',

	favicon
} as const;

export function pageTitle(...parts: (string | null | undefined)[]): string {
	return [...parts, BRAND.company].filter(Boolean).join(' · ');
}

export const COOKIES = {
	/** The API's session. Set by the API itself, HttpOnly: the panel never
	    reads it, it only passes it on from a server load. Over https it is
	    the __Host- one, which no sibling subdomain can plant. */
	session: `${BRAND.slug}_session`,
	secureSession: `__Host-${BRAND.slug}_session`,

	theme: `${BRAND.slug}-theme`,

	sidebar: `${BRAND.slug}-sidebar`,

	branches: `${BRAND.slug}-sidebar-closed`,

	timeZone: `${BRAND.slug}-time-zone`
} as const;

export const ADMIN_API_IDENTIFIER = `urn:${BRAND.slug}:admin-api`;

export const ADMIN_API_PATH = '/api/v1/admin';
