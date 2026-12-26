import favicon from '#lib/assets/favicon.svg';

export const BRAND = {
	/** What the names below are built from, and the recovery codes' file name: lower-case letters
	    and digits, as the server's. */
	slug: 'iam',

	company: 'Avtotet',

	icon: 'ri-shield-keyhole-line',

	favicon
} as const;

export const COOKIES = {
	/** This app's session: the tokens it signed in with, sealed (#lib/server/seal.ts), HttpOnly.
	    Over https the __Host- one, which no sibling subdomain can plant. Named apart from the
	    sign-in pages' cookies, which on localhost every port shares. */
	session: `${BRAND.slug}_my_session`,
	secureSession: `__Host-${BRAND.slug}_my_session`,

	/** A sign-in on its way: the state, nonce and PKCE verifier, for ten minutes. */
	signIn: `${BRAND.slug}_my_sign_in`,
	secureSignIn: `__Host-${BRAND.slug}_my_sign_in`,

	theme: `${BRAND.slug}-account-theme`,

	language: `${BRAND.slug}-account-language`
} as const;

/** The my API, which this app's tokens are for: the server's brand.MyAPIIdentifier. */
export const MY_API = `urn:${BRAND.slug}:my-api` as const;

export const CLIENT_ID = 'my';

export const LANGUAGE_DEPENDENCY = `${BRAND.slug}:language` as const;
