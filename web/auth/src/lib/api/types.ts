import type { PublicKeyCredentialRequestOptionsJSON } from '@simplewebauthn/browser';

export type Application = {
	account: boolean;
	allow_registration: boolean;
	logo_url: string;
	name: string;
	privacy_url: string;
	terms_url: string;
	website_url: string;
};

export type Organization = {
	privacy_url: string;
	support_email: string;
	support_phone: string;
	terms_url: string;
	timezone: string;
};

export type LoginStep =
	'identifier' | 'password' | 'social' | 'email_code' | 'phone_code' | 'totp' | 'terms' | 'consent';

export type LoginOptions = {
	allow_email_change: boolean;
	allow_password_reset: boolean;
	allow_registration: boolean;
	allow_sign_in: boolean;
	phone_channels: PhoneChannel[];
	phone_countries: string[];
	phone_default_country: string;
	steps: LoginStep[];
};

export type PhoneChannel = 'telegram' | 'whatsapp';

export type PhoneChallenge = {
	attempts_left: number;
	channel: PhoneChannel;
	channels: PhoneChannel[];
	code_length: number;
	expires_at: string;
	handle: string;
	phone: string;
	resend_after: number;
};

export type PublicLanguage = {
	code: string;
	name: string;
	native_name: string;
};

export type SocialProvider = {
	kind: string;
	name: string;
	slug: string;
};

export type SSOConnection = {
	name: string;
	protocol: 'oidc' | 'saml';
	slug: string;
};

export type SignInRequest = {
	application: Application;
	expires_at: string;
	login_hint: string;
};

export type CodeChallenge = {
	attempts_left: number;
	code_length: number;
	email: string;
	expires_at: string;
	/**
	 * Names the sign-in. The page keeps it and sends it back with the code; the code alone is no
	 * use without it.
	 */
	handle: string;
	resend_after: number;
};

export type IdentifierKind = 'email' | 'phone';

export type Started = {
	code?: CodeChallenge;
	kind: IdentifierKind;
	phone?: PhoneChallenge;
};

export type SignedInUser = {
	email: string;
	first_name: string;
	id: string;
	last_name: string;
	phone: string;
	username: string;
};

export type SignedIn = {
	password_change_required?: boolean;
	recovery_codes?: string[];
	redirect_to?: string;
	reset_token?: string;
	second_factor?: boolean;
};

export type SecondFactorMethod = 'totp' | 'passkey' | 'recovery_code';

/** What the second-factor page offers. The sign-in itself is named by a cookie the page never sees. */
export type SecondFactorChallenge = {
	application?: Application;
	/**
	 * The account has no second factor and the application requires one: `methods` are what may be
	 * set up, and setting one up finishes the sign-in.
	 */
	enrol: boolean;
	expires_at: string;
	methods: SecondFactorMethod[];
	passkey?: PublicKeyCredentialRequestOptionsJSON;
	step_up: boolean;
};

export type SecondFactorAnswer =
	| {
			code: string;
	  }
	| {
			passkey: unknown;
	  };

export type AuthenticatorSecret = {
	secret: string;
	uri: string;
};

export type RequestedScope = {
	api?: string;
	description: string;
	name: string;
};

export type ConsentPage = {
	application: Application;
	scopes: RequestedScope[];
};

export type DevicePage = {
	agreements: boolean;
	application: Application;
	requested_from: DeviceOrigin;
	scopes: RequestedScope[];
};

export type StepAnswer = {
	request: string;
	yes: boolean;
};

export type RegisterInput = {
	accept_terms: boolean;
	email: string;
	password: string;
	/**
	 * The application sign-in under way; left out on the account's own sign-in page, where the
	 * default login flow decides.
	 */
	request?: string;
};

export type DeviceOrigin = {
	at: string;
	ip: string;
	user_agent: string;
};
