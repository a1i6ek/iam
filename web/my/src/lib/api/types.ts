export type Application = {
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

export type PublicLanguage = {
	code: string;
	name: string;
	native_name: string;
};

export type Factor = {
	added_at: string;
	id: string;
	label: string;
	last_used_at: string | null;
};

export type TwoStep = {
	asks_password: boolean;
	authenticator: Factor | null;
	enabled: boolean;
	offered: boolean;
	passkeys: Factor[];
	recovery_codes_left: number;
};

export type RecoveryCodes = {
	recovery_codes: string[] | null;
};

export type AuthenticatorSecret = {
	secret: string;
	uri: string;
};

export type User = {
	avatar: string;
	created_at: string;
	delete_after: string | null;
	email: string;
	email_verified: boolean;
	first_name: string;
	has_password: boolean;
	id: string;
	last_login_at: string | null;
	last_name: string;
	phone: string;
	phone_verified: boolean;
	username: string;
};

export type Session = {
	current: boolean;
	expires_at: string;
	id: string;
	ip: string;
	last_used_at: string;
	provider: SessionProvider | null;
	signed_in_at: string;
	user_agent: string;
};

export type ProviderConnection = {
	connected_at: string;
	email: string;
	kind: string;
	last_login_at: string | null;
	provider: string;
};

export type SessionProvider = {
	kind: string;
	name: string;
};

export type ConnectedApplication = {
	authorized_at: string;
	client_id: string;
	last_used_at: string;
	logo_url: string;
	name: string;
	scopes: string[];
	website_url: string;
};
