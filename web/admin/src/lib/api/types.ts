export type Admin = {
	avatar_url: string;
	email: string;
	first_name: string;
	full_name: string;
	id: string;
	is_super_admin: boolean;
	last_login_at?: string;
	last_name: string;
	mfa_enabled: boolean;
	/**
	 * What the whole-panel roles allow. The panel shows and hides its controls by these; the
	 * server checks them regardless.
	 */
	permissions: AdminPermissionName[];
	roles: string[];
	scoped_permissions: {
		[key: string]: AdminPermissionName[];
	};
	status: string;
	username: string;
};

export type SessionState = 'none' | 'signed_in' | 'mfa' | 'enroll';

export type LoginResult =
	| {
			admin: Admin;
			next?: unknown;
	  }
	| {
			admin?: unknown;
			next: 'mfa' | 'enroll';
	  };

export type MfaStatus = {
	confirmed_at: string | null;
	enabled: boolean;
	last_used_at: string | null;
	passkeys: AdminPasskey[];
	recovery_codes_left: number;
	required: boolean;
};

export type AdminPasskey = {
	added_at: string;
	id: string;
	label: string;
	last_used_at: string | null;
};

export type MfaEnrolment = {
	secret: string;
	uri: string;
};

export type AdminPermissionName =
	| 'activity.read'
	| 'users.read'
	| 'users.write'
	| 'user_fields.write'
	| 'apis.read'
	| 'apis.write'
	| 'organization.read'
	| 'organization.write'
	| 'social.read'
	| 'social.write'
	| 'login_flows.read'
	| 'login_flows.write'
	| 'sso.read'
	| 'sso.write'
	| 'languages.read'
	| 'languages.write'
	| 'applications.read'
	| 'applications.write'
	| 'user_roles.write'
	| 'role_assignments.write';

export type AdminPermission = {
	description: string;
	group: string;
	name: AdminPermissionName;
	scopable: boolean;
};

export type AdminStatus = 'active' | 'suspended' | 'disabled' | 'invited';

export type AdminAssignment = {
	application: Reference | null;
	id: string;
	role: Reference;
};

export type AdminRecord = {
	assignments: AdminAssignment[];
	created_at: string;
	email: string;
	first_name: string;
	full_name: string;
	id: string;
	is_super_admin: boolean;
	last_login_at: string | null;
	last_login_ip: string;
	last_name: string;
	mfa_enabled: boolean;
	permissions: AdminPermissionName[];
	scoped_permissions: {
		[key: string]: AdminPermissionName[];
	};
	status: AdminStatus;
	updated_at: string;
	username: string;
};

export type AdminAssignmentInput = {
	application_id: string | null;
	role_id: string;
};

export type AdminInput = {
	assignments: AdminAssignmentInput[];
	confirm_password?: string;
	email: string;
	first_name: string;
	last_name: string;
	password?: string;
	status: 'active' | 'suspended' | 'disabled';
};

export type AdminPage = {
	admins: AdminRecord[];
	limit: number;
	offset: number;
	total: number;
};

export type AdminRole = {
	admin_count: number;
	created_at: string;
	description: string;
	id: string;
	is_builtin: boolean;
	name: string;
	permissions: AdminPermissionName[];
	updated_at: string;
};

export type AdminRoleInput = {
	description: string;
	name: string;
	permissions: AdminPermissionName[];
};

export type ApplicationProfile = 'web' | 'spa' | 'native' | 'desktop' | 'machine';

export type AuthMethod = 'client_secret_basic' | 'client_secret_post' | 'private_key_jwt' | 'none';

export type JsonWebKey = {
	alg?: string;
	crv?: string;
	e?: string;
	kid?: string;
	kty: string;
	n?: string;
	use?: string;
	x?: string;
	y?: string;
};

export type JsonWebKeySet = {
	keys: JsonWebKey[];
};

export type GrantType =
	| 'authorization_code'
	| 'refresh_token'
	| 'client_credentials'
	| 'urn:ietf:params:oauth:grant-type:device_code';

export type Scope = 'openid' | 'profile' | 'email' | 'phone' | 'offline_access' | 'roles';

export type Application = {
	access_token_lifetime: number;
	allow_registration: boolean;
	/**
	 * The origins a browser may call the provider's endpoints from for this application. Empty, a
	 * web or SPA application allows its redirect URIs' origins; a machine allows none.
	 */
	allowed_origins: string[];
	android_apps: AndroidApp[];
	assert_roles: boolean;
	/**
	 * Where the server posts a logout token when a session the application signed someone in
	 * through ends; empty, it is not told.
	 */
	backchannel_logout_uri: string;
	client_id: string;
	client_id_issued_at: number;
	created_at: string;
	description: string;
	grant_types: GrantType[];
	has_secret: boolean;
	id: string;
	id_token_lifetime: number;
	/** What its ID tokens and logout tokens are signed with. */
	id_token_signed_response_alg: 'RS256' | 'PS256' | 'ES256';
	ios_app_ids: string[];
	is_enabled: boolean;
	/**
	 * What the application is configured with to find this server; its discovery document is at
	 * <issuer>/.well-known/openid-configuration.
	 */
	issuer: string;
	jwks: JsonWebKeySet | null;
	jwks_uri: string;
	/** When it last got a token, to the minute; null if it never has. */
	last_used_at: string | null;
	login_flow_id: string | null;
	logo_url: string;
	name: string;
	native_sign_in: boolean;
	app_attestation: AppAttestation;
	attestation_allows_development: boolean;
	/** The Play Console's decryption key is kept, sealed; it is never sent back. */
	has_play_integrity_decryption_key: boolean;
	play_integrity_verification_key: string;
	play_integrity_device_verdict: DeviceVerdict;
	post_logout_redirect_uris: string[];
	/** When the secret the last rotation replaced stops working; null once it has. */
	previous_secret_until: string | null;
	privacy_url: string;
	profile: ApplicationProfile;
	redirect_uris: string[];
	/** How long people stay signed in unused, in seconds: each refresh token lasts this long from
	    its issue, so a family in use never ends until it is revoked. */
	refresh_token_idle_lifetime: number;
	require_pushed_authorization_requests: boolean;
	require_role_assignment: boolean;
	response_types: string[];
	role_count: number;
	scopes: Scope[];
	secret_created_at: string | null;
	secret_hint: string;
	terms_url: string;
	token_auth_method: AuthMethod;
	updated_at: string;
	website_url: string;
};

export type AndroidApp = {
	package_name: string;
	sha256_cert_fingerprints: string[];
};

/**
 * An application's settings. Every field may be left out; an update keeps what the application
 * has, and a new one takes its profile's settings, so creating one needs only a profile, a name
 * and, to sign users in, a redirect URI. token_auth_method must be one the profile allows.
 */
export type ApplicationInput = {
	access_token_lifetime?: number;
	allow_registration?: boolean;
	/**
	 * The origins a browser may call the provider's endpoints from for this application. Empty, a
	 * web or SPA application allows its redirect URIs' origins; a machine allows none.
	 */
	allowed_origins?: string[];
	android_apps?: AndroidApp[];
	assert_roles?: boolean;
	/**
	 * Where the server posts a logout token when a session the application signed someone in
	 * through ends; empty, it is not told.
	 */
	backchannel_logout_uri?: string;
	description?: string;
	grant_types?: GrantType[];
	id_token_lifetime?: number;
	/** What its ID tokens and logout tokens are signed with. */
	id_token_signed_response_alg?: 'RS256' | 'PS256' | 'ES256';
	ios_app_ids?: string[];
	is_enabled?: boolean;
	jwks?: JsonWebKeySet | null;
	jwks_uri?: string;
	login_flow_id?: string;
	logo_url?: string;
	name?: string;
	native_sign_in?: boolean;
	app_attestation?: AppAttestation;
	attestation_allows_development?: boolean;
	play_integrity_decryption_key?: string;
	play_integrity_verification_key?: string;
	play_integrity_device_verdict?: DeviceVerdict;
	post_logout_redirect_uris?: string[];
	privacy_url?: string;
	profile?: ApplicationProfile;
	redirect_uris?: string[];
	refresh_token_idle_lifetime?: number;
	require_pushed_authorization_requests?: boolean;
	require_role_assignment?: boolean;
	scopes?: Scope[];
	terms_url?: string;
	token_auth_method?: AuthMethod;
	website_url?: string;
};

export type ApplicationSettings = Required<ApplicationInput>;

export type AppAttestation = 'off' | 'monitor' | 'required';

export type DeviceVerdict = 'basic' | 'device' | 'strong';

export type ApplicationWithSecret = {
	application: Application;
	client_secret?: string;
};

export type StarterInput = {
	name: string;
	website_callback_url: string;
	mobile_callback_url: string;
	api_identifier: string;
};

export type StarterAPI = {
	id: string;
	name: string;
	identifier: string;
};

/** What the quick setup made; the website's secret is shown this once. */
export type StarterSet = {
	api: StarterAPI;
	website: Application;
	mobile: Application;
	website_client_secret: string;
};

export type ApplicationPage = {
	applications: Application[];
	limit: number;
	offset: number;
	total: number;
};

export type SetupInput = {
	email: string;
	first_name: string;
	last_name: string;
	password: string;
};

export type ActivityTarget = {
	id: string;
	name?: string;
	type: string;
};

export type ActivityEvent = {
	action: string;
	actor: string;
	created_at: string;
	detail?: string;
	id: string;
	ip: string;
	target: ActivityTarget | null;
};

export type LogEntry = {
	action: string;
	actor: string;
	/**
	 * Who acted. An administrator in the panel, a person at the sign-in pages, or the server on
	 * its own.
	 */
	actor_type: 'admin' | 'user' | 'system';
	created_at: string;
	detail?: string;
	id: string;
	ip: string;
	/**
	 * What else the entry recorded. Left out unless the administrator may see the record it is
	 * about.
	 */
	metadata?: {
		[key: string]: unknown;
	};
	target: ActivityTarget | null;
	user_agent: string;
};

export type LogPage = {
	logs: LogEntry[];
	next: string;
	total?: number;
	total_capped?: boolean;
};

export type LogFilter = {
	actions?: string[];
	actor?: string;
	actor_types?: ('admin' | 'user' | 'system')[];
	from?: string;
	ip?: string;
	q?: string;
	target_types?: string[];
	to?: string;
};

export type OverviewDays = 7 | 14 | 30 | 90;

/** A way in, as a sign-in recorded it; '' for one recorded before the way was kept. */
export type SignInWay = {
	method: 'password' | 'code' | 'passkey' | 'social' | '';
	/** The social provider's slug, and its name while it is configured. */
	name: string;
	provider: string;
	sign_ins: number;
};

export type Overview = {
	activity: ActivityEvent[];
	counts: {
		active_sessions: number;
		active_users: number;
		admins: number;
		api_scopes: number;
		apis: number;
		applications: number;
		blocked_users: number;
		deleting_users: number;
		enabled_applications: number;
		live_sessions: number;
		locked_admins: number;
		new_users: number;
		signed_in: number;
		user_roles: number;
		users: number;
	};
	daily: {
		day: string;
		events: number;
		failures: number;
		new_users: number;
		sign_ins: number;
	}[];
	days: OverviewDays;
	methods: {
		two_step: number;
		ways: SignInWay[];
	};
	previous: {
		new_users: number;
		sign_ins: {
			blocked: number;
			failed: number;
			since: string;
			succeeded: number;
		};
		since: string;
	};
	sign_ins: {
		blocked: number;
		failed: number;
		since: string;
		succeeded: number;
	};
	top_actors: {
		actor: string;
		events: number;
	}[];
};

export type AdminSession = {
	active: boolean;
	created_at: string;
	current: boolean;
	expires_at: string;
	id: string;
	ip: string;
	user_agent: string;
};

export type FieldType = 'text' | 'number' | 'bool' | 'email' | 'date';

export type FieldRules = {
	is_required: boolean;
	is_unique: boolean;
	max: number | null;
	min: number | null;
	starts_with: string;
};

export type UserField = {
	id?: string;
	is_builtin: boolean;
	is_required: boolean;
	is_unique: boolean;
	label: string;
	max: number | null;
	min: number | null;
	name: string;
	position: number;
	starts_with: string;
	type: FieldType;
};

export type FieldInput = {
	is_required: boolean;
	is_unique: boolean;
	label: string;
	max: number | null;
	min: number | null;
	name: string;
	starts_with: string;
	type: FieldType;
};

export type SocialAccount = {
	connected_at: string;
	email: string;
	id: string;
	kind: SocialKind;
	last_login_at: string | null;
	provider: string;
	slug: string;
};

export type UserDeletion = {
	delete_after: string | null;
	is_blocked: boolean;
};

export type UserRecord = {
	agreements_accepted_at: string | null;
	created_at: string;
	data: {
		[key: string]: unknown;
	} | null;
	delete_after: string | null;
	email: string;
	first_name: string;
	has_password: boolean;
	id: string;
	is_active: boolean;
	is_blocked: boolean;
	is_email_verified: boolean;
	is_password_temporary: boolean;
	is_phone_verified: boolean;
	last_login_at: string | null;
	last_name: string;
	phone: string;
	roles: UserRoleRef[];
	social_accounts: SocialAccount[];
	two_step_enabled: boolean;
	updated_at: string;
	username: string;
};

export type UserInput = {
	confirm_password?: string;
	data: {
		[key: string]: unknown;
	};
	email: string;
	first_name: string;
	is_active: boolean;
	is_email_verified: boolean;
	is_password_temporary: boolean;
	is_phone_verified: boolean;
	last_name: string;
	password?: string;
	phone: string;
	username: string;
};

export type UserPage = {
	limit: number;
	offset: number;
	total: number;
	users: UserRecord[];
};

export type Reference = {
	id: string;
	name: string;
};

export type UserRoleRef = {
	application_id: string | null;
	id: string;
	name: string;
};

export type RoleMapping = {
	application: {
		client_id: string;
		id: string;
		name: string;
	} | null;
	assigned: boolean;
	composite: boolean;
	description: string;
	id: string;
	name: string;
	via: Reference[];
};

export type Role = {
	api_scopes: APIScopeRef[];
	application_id: string | null;
	created_at: string;
	description: string;
	id: string;
	inherited_roles: UserRoleRef[];
	inherits: UserRoleRef[];
	is_default: boolean;
	name: string;
	/** Never given by a single sign-on connection, itself or in a role that includes it. */
	sso_excluded: boolean;
	updated_at: string;
	user_count: number;
};

export type RoleInput = {
	api_scopes?: string[];
	application_id: string | null;
	description: string;
	inherits: string[];
	is_default: boolean;
	name: string;
	sso_excluded?: boolean;
};

export type RolePage = {
	limit: number;
	offset: number;
	roles: Role[];
	total: number;
};

export type API = {
	allow_offline_access: boolean;
	application_count: number;
	created_at: string;
	description: string;
	enforce_roles: boolean;
	id: string;
	identifier: string;
	issuer: string;
	jwks_uri: string;
	name: string;
	role_count: number;
	scopes: APIScope[];
	signing_algorithm: SigningAlgorithm;
	system: '' | 'admin' | 'my';
	token_lifetime: number;
	updated_at: string;
};

export type SigningAlgorithm = 'RS256' | 'PS256' | 'ES256';

export type APIScope = {
	description: string;
	id: string;
	is_default: boolean;
	name: string;
};

export type APIApplication = {
	allowed: string[];
	authorized: boolean;
	client_id: string;
	id: string;
	is_enabled: boolean;
	name: string;
	profile: ApplicationProfile;
};

/**
 * An application, and whether it may introspect an API's access tokens whichever client they were
 * issued to. Only a confidential one may.
 */
export type APIIntrospector = {
	client_id: string;
	confidential: boolean;
	id: string;
	listed: boolean;
	name: string;
	profile: ApplicationProfile;
};

/**
 * A rule letting one application exchange another's tokens for an API's (RFC 8693), acting for
 * their subject, with at most these scopes.
 */
export type APIExchangeRule = {
	application_id: string;
	scopes: string[];
	subject_application_id: string;
};

export type LogoutDelivery = {
	created_at: string;
	delivered_at: string | null;
	id: string;
	last_error: string;
	next_try_at: string | null;
	session_id: string;
	status: 'pending' | 'delivered' | 'failed';
	attempts: number;
	user_id: string;
};

export type APILogEntry = {
	action: string;
	actor: string;
	created_at: string;
	id: string;
	ip: string;
	metadata: {
		[key: string]: unknown;
	} | null;
};

export type APIScopeRef = {
	api_id: string;
	id: string;
	name: string;
};

export type APIInput = {
	allow_offline_access: boolean;
	description: string;
	enforce_roles: boolean;
	identifier: string;
	name: string;
	scopes: {
		description: string;
		id?: string;
		is_default: boolean;
		name: string;
	}[];
	signing_algorithm: SigningAlgorithm;
	token_lifetime: number;
};

export type APIAccess = {
	authorized: boolean;
	enforce_roles: boolean;
	id: string;
	identifier: string;
	name: string;
	scopes: {
		allowed: boolean;
		description: string;
		id: string;
		is_default: boolean;
		name: string;
	}[];
};

export type TokenPreviewInput = {
	audience: string;
	scope: string;
	user_id: string | null;
};

export type ScopeDecision = {
	granted: boolean;
	is_default?: boolean;
	kind: 'openid' | 'api';
	reason: string;
	scope: string;
};

export type TokenPreview = {
	access_token?: {
		[key: string]: unknown;
	};
	access_token_header?: {
		[key: string]: unknown;
	};
	decisions: ScopeDecision[];
	id_token?: {
		[key: string]: unknown;
	};
	issued: boolean;
	reason?: string;
};

export type Organization = {
	created_at: string;
	logo_version: string;
	name: string;
	privacy_url: string;
	support_email: string;
	support_phone: string;
	terms_url: string;
	timezone: string;
};

export type OrganizationSettings = {
	name: string;
	privacy_url: string;
	support_email: string;
	support_phone: string;
	terms_url: string;
	timezone: string;
};

export type OrganizationInput = {
	name?: string;
	privacy_url?: string;
	support_email?: string;
	support_phone?: string;
	terms_url?: string;
	timezone?: string;
};

export type SocialKind = 'google' | 'apple' | 'yandex' | 'vk' | 'telegram' | 'oidc';

export type SocialTokenAuth = 'basic' | 'post';

export type SocialSpec = {
	/** The native sign-in takes an id_token from this kind's own app SDK. */
	app_tokens: boolean;
	authorize_url: string;
	custom: boolean;
	docs: string;
	kind: SocialKind;
	label: string;
	/** The code is traded without a client secret, PKCE alone binding it (VK ID). */
	public_exchange: boolean;
	scopes: string[];
	signed_secret: boolean;
	token_auth: SocialTokenAuth;
	token_url: string;
	userinfo_url: string;
};

export type SocialProvider = {
	allow_registration: boolean;
	authorize_url: string;
	callback_url: string;
	client_id: string;
	created_at: string;
	has_client_secret: boolean;
	has_private_key: boolean;
	id: string;
	identities: number;
	is_enabled: boolean;
	key_id: string;
	kind: SocialKind;
	link_verified_emails: boolean;
	link_verified_phones: boolean;
	name: string;
	/** The provider's client ids of the organisation's own apps, whose id_tokens it takes. */
	native_client_ids: string[];
	position: number;
	scopes: string[];
	slug: string;
	team_id: string;
	token_auth: SocialTokenAuth | '';
	token_auth_used: SocialTokenAuth;
	token_url: string;
	userinfo_url: string;
};

export type SocialProviderInput = {
	allow_registration?: boolean;
	authorize_url?: string;
	client_id?: string;
	client_secret?: string;
	is_enabled?: boolean;
	key_id?: string;
	kind?: SocialKind;
	link_verified_emails?: boolean;
	link_verified_phones?: boolean;
	name?: string;
	native_client_ids?: string[];
	private_key?: string;
	scopes?: string[];
	slug?: string;
	team_id?: string;
	token_auth?: SocialTokenAuth | '';
	token_url?: string;
	userinfo_url?: string;
};

export type AdminSecurity = {
	administrators: number;
	idle_timeout_minutes: number;
	require_mfa: boolean;
	with_mfa: number;
};

export type LoginStep =
	'identifier' | 'password' | 'social' | 'email_code' | 'phone_code' | 'totp' | 'terms' | 'consent';

export type LoginStepSpec = {
	description: string;
	fixed: boolean;
	implemented: boolean;
	label: string;
	step: LoginStep;
};

export type LoginFlow = {
	allow_email_change: boolean;
	allow_password_reset: boolean;
	allow_registration: boolean;
	allow_remember_me: boolean;
	allow_sign_in: boolean;
	applications: number;
	created_at: string;
	description: string;
	id: string;
	is_default: boolean;
	is_enabled: boolean;
	name: string;
	planned: LoginStep[];
	require_second_factor: boolean;
	require_verified_email: boolean;
	session_lifetime_hours: number;
	slug: string;
	steps: LoginStep[];
	updated_at: string;
	verify_email_on_register: boolean;
};

export type LoginFlowInput = {
	allow_email_change?: boolean;
	allow_password_reset?: boolean;
	allow_registration?: boolean;
	allow_remember_me?: boolean;
	allow_sign_in?: boolean;
	description?: string;
	is_default?: boolean;
	is_enabled?: boolean;
	name?: string;
	require_second_factor?: boolean;
	require_verified_email?: boolean;
	session_lifetime_hours?: number;
	slug?: string;
	steps?: LoginStep[];
	verify_email_on_register?: boolean;
};

export type SessionProvider = {
	kind: SocialKind | '';
	name: string;
};

export type UserSessionRecord = {
	expires_at: string;
	id: string;
	ip: string;
	provider: SessionProvider | null;
	signed_in_at: string;
	user: {
		email: string;
		id: string;
		identifier: string;
		name: string;
	};
	user_agent: string;
};

export type UserSessionPage = {
	next?: string;
	sessions: UserSessionRecord[];
};

export type LocaleApp = 'iam';

export type Language = {
	apps: LocaleApp[];
	base: boolean;
	built_in: boolean;
	code: string;
	coverage: {
		iam?: number;
	};
	is_default: boolean;
	is_enabled: boolean;
	missing: {
		iam?: number;
	};
	name: string;
	native_name: string;
	position: number;
	updated_at: string;
};

export type LanguageList = {
	apps: LocaleApp[];
	languages: Language[];
};

export type LanguageInput = {
	is_default?: boolean;
	is_enabled?: boolean;
	name?: string;
	native_name?: string;
	position?: number;
};

export type NewLanguageInput = {
	code: string;
	copy_from?: string;
	is_default?: boolean;
	is_enabled?: boolean;
	name: string;
	native_name: string;
};

export type Translation = {
	app: LocaleApp;
	base: {
		[key: string]: string;
	};
	keys: string[];
	messages: {
		[key: string]: string;
	};
};

export type SSOProtocol = 'oidc' | 'saml';

export type SSORoleMapping = {
	group: string;
	role_id: string;
};

export type SSOSecondFactor = 'local' | 'provider';

export type SSOClientAuth = 'client_secret' | 'private_key_jwt';

export type SSOConnection = {
	/** OpenID Connect: the id_token amr values that count as the provider's second factor. */
	accepted_amr: string[];
	/** With limit_applications, the only applications its people reach through it. */
	applications: string[];
	assume_email_verified: boolean;
	/** OpenID Connect: how this server proves itself at the provider's token endpoint. */
	client_auth: SSOClientAuth;
	client_id: string;
	create_users: boolean;
	created_at: string;
	/** Its domains' DNS records: it signs nobody in at one not proved. */
	domain_proofs: SSODomainProof[];
	domains: string[];
	email_attribute: string;
	enforce_domains: boolean;
	first_name_attribute: string;
	groups_attribute: string;
	has_client_secret: boolean;
	id: string;
	identity_provider?: SSOIdentityProvider;
	is_enabled: boolean;
	issuer: string;
	last_name_attribute: string;
	limit_applications: boolean;
	matching: 'link' | 'deny';
	metadata: string;
	/**
	 * SAML: when the metadata was last read from metadata_url, and why that failed ("" when it did
	 * not). A failed read keeps the last good copy.
	 */
	metadata_checked_at?: string;
	metadata_error: string;
	metadata_url: string;
	mfa_contexts: string[];
	name: string;
	name_id_format: 'email' | 'persistent' | 'unspecified';
	protocol: SSOProtocol;
	role_mappings: SSORoleMapping[];
	scopes: string[];
	/**
	 * Who answers for the second factor a flow requires: this server, or the provider when its
	 * answer shows one (falling back to this server's when it does not).
	 */
	second_factor: SSOSecondFactor;
	service_provider: {
		acs_url?: string;
		callback_url?: string;
		certificate?: string;
		entity_id?: string;
		jwks_url?: string;
		metadata_url?: string;
	};
	/** The longest a sign-in through it lasts, however much it is used; 0 is as long as the flow lets it. */
	session_lifetime_hours: number;
	show_on_login: boolean;
	sign_requests: boolean;
	slug: string;
	sync_profile: boolean;
	sync_roles: boolean;
	updated_at: string;
	users: number;
};

export type SSOIdentityProvider = {
	certificate_expires?: string;
	certificates: number;
	entity_id: string;
	sso_url: string;
};

export type SSOConnectionInput = {
	/** OpenID Connect: the id_token amr values that count as the provider's second factor. */
	accepted_amr?: string[];
	applications?: string[];
	assume_email_verified?: boolean;
	/** OpenID Connect: how this server proves itself at the provider's token endpoint. */
	client_auth?: SSOClientAuth;
	client_id?: string;
	client_secret?: string;
	create_users?: boolean;
	domains?: string[];
	email_attribute?: string;
	/** Signs out, as the change is saved, whoever came in through it and, where it is required, everyone at its domains. */
	end_sessions?: boolean;
	enforce_domains?: boolean;
	first_name_attribute?: string;
	groups_attribute?: string;
	is_enabled?: boolean;
	issuer?: string;
	last_name_attribute?: string;
	limit_applications?: boolean;
	matching?: 'link' | 'deny';
	metadata?: string;
	metadata_url?: string;
	mfa_contexts?: string[];
	name?: string;
	name_id_format?: 'email' | 'persistent' | 'unspecified';
	protocol?: SSOProtocol;
	role_mappings?: SSORoleMapping[];
	scopes?: string[];
	/**
	 * Who answers for the second factor a flow requires: this server, or the provider when its
	 * answer shows one (falling back to this server's when it does not).
	 */
	second_factor?: SSOSecondFactor;
	session_lifetime_hours?: number;
	show_on_login?: boolean;
	sign_requests?: boolean;
	slug?: string;
	sync_profile?: boolean;
	sync_roles?: boolean;
};

export type SSOTestInput = {
	issuer?: string;
	metadata?: string;
	metadata_url?: string;
	protocol: SSOProtocol;
	scopes?: string[];
};

export type SSOTestResult = {
	authorization_endpoint?: string;
	identity_provider?: SSOIdentityProvider;
	issuer?: string;
	jwks_uri?: string;
	metadata?: string;
	token_endpoint?: string;
	unsupported_scopes?: string[];
};

export type SSODomainProof = {
	checked_at: string | null;
	domain: string;
	method: '' | 'dns';
	/** When the record of a proved domain was first found gone. */
	missing_since: string | null;
	proved: boolean;
	record_name: string;
	record_value: string;
	verified_at: string | null;
};

export type MailEncryption = 'starttls' | 'tls' | 'none';

export type MailSettings = {
	encryption: MailEncryption;
	from_address: string;
	from_name: string;
	has_password: boolean;
	host: string;
	is_enabled: boolean;
	port: number;
	test_addresses: string[];
	username: string;
};

export type MailResponse = {
	encryptions: MailEncryption[];
	mail: MailSettings;
};

export type PhoneChannel = 'telegram' | 'whatsapp';

/** How sign-in codes reach phones. Tokens are never sent back; only whether one is stored. */
export type PhoneSettings = {
	channels: PhoneChannel[];
	countries: string[];
	default_country: string;
	has_telegram_token: boolean;
	has_whatsapp_app_secret: boolean;
	has_whatsapp_token: boolean;
	telegram_enabled: boolean;
	test_numbers: string[];
	whatsapp_callback_url: string;
	whatsapp_enabled: boolean;
	whatsapp_failed_at: string | null;
	whatsapp_failure: string;
	whatsapp_language: string;
	whatsapp_phone_number_id: string;
	whatsapp_reported_at: string | null;
	whatsapp_template: string;
	whatsapp_template_languages: Record<string, string>;
	whatsapp_verify_token: string;
};

export type PhoneResponse = {
	phone: PhoneSettings;
};

/** Omitted fields stay. A token left out is kept; "" clears it. */
export type PhoneSettingsInput = {
	countries?: string[];
	default_country?: string;
	telegram_enabled?: boolean;
	telegram_token?: string;
	test_numbers?: string[];
	whatsapp_app_secret?: string;
	whatsapp_enabled?: boolean;
	whatsapp_language?: string;
	whatsapp_phone_number_id?: string;
	whatsapp_template?: string;
	whatsapp_template_languages?: Record<string, string>;
	whatsapp_token?: string;
};

export type PhoneTestInput = PhoneSettingsInput & {
	channel: PhoneChannel;
	language?: string;
	phone: string;
};

export type PhoneTestResult = {
	channel: PhoneChannel;
	sent: boolean;
	to: string;
};

export type MailSettingsInput = {
	encryption?: MailEncryption;
	from_address?: string;
	from_name?: string;
	host?: string;
	is_enabled?: boolean;
	password?: string;
	port?: number;
	test_addresses?: string[];
	username?: string;
};

export type MailTestInput = {
	encryption?: MailEncryption;
	from_address?: string;
	from_name?: string;
	host?: string;
	is_enabled?: boolean;
	password?: string;
	port?: number;
	to: string;
	username?: string;
};

export type MailParam = {
	description: string;
	name: string;
};

export type MailMessageSpec = {
	body_key: string;
	description: string;
	kind: string;
	label: string;
	params: MailParam[];
	subject_key: string;
};

export type MailLanguageContent = {
	base: {
		[key: string]: string;
	};
	code: string;
	messages: {
		[key: string]: string;
	};
	name: string;
	native_name: string;
	offered: boolean;
};

export type MailContent = {
	languages: MailLanguageContent[];
	messages: MailMessageSpec[];
};

export type OTPSettings = {
	code_length: number;
	lifetime_minutes: number;
	max_attempts: number;
	resend_seconds: number;
};

export type OTPLimits = {
	max_attempts: number;
	max_length: number;
	max_lifetime_minutes: number;
	max_resend_seconds: number;
	min_length: number;
};

export type OTPFlow = {
	id: string;
	is_default: boolean;
	is_enabled: boolean;
	name: string;
	slug: string;
};

export type OTPResponse = {
	flows: OTPFlow[];
	limits: OTPLimits;
	otp: OTPSettings;
};

export type OTPSettingsInput = {
	code_length?: number;
	lifetime_minutes?: number;
	max_attempts?: number;
	resend_seconds?: number;
};
