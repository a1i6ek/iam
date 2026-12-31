import type {
	SSOConnection,
	SSOConnectionInput,
	SSOProtocol,
	SSORoleMapping,
	SSOSecondFactor,
	SSOTestInput,
	SSOClientAuth
} from '#lib/api/index.js';

export const ssoTabs = ['overview', 'provider', 'domains', 'access', 'people'] as const;

export type SSOTab = (typeof ssoTabs)[number];

export type Missing = { text: string; tab: SSOTab };

export class SSOForm {
	protocol = $state<SSOProtocol>('oidc');
	name = $state('');
	slug = $state('');
	/** The identifier the connection is made with: the one typed, or one made
	    from its name as the server would. Its addresses are built on it. */
	identifier = $derived(identifierFrom(this.slug, this.name));

	issuer = $state('');
	clientId = $state('');
	clientSecret = $state('');
	clientAuth = $state<SSOClientAuth>('client_secret');
	scopes = $state('');

	metadataUrl = $state('');
	metadata = $state('');
	nameIdFormat = $state<SSOConnection['name_id_format']>('email');
	signRequests = $state(false);
	assumeEmailVerified = $state(false);

	domains = $state<string[]>([]);
	enforceDomains = $state(false);
	showOnLogin = $state(true);

	limitApplications = $state(false);
	applications = $state<string[]>([]);
	sessionLifetimeHours = $state(0);

	matching = $state<SSOConnection['matching']>('link');
	createUsers = $state(true);
	syncProfile = $state(true);
	emailAttribute = $state('');
	firstNameAttribute = $state('');
	lastNameAttribute = $state('');
	groupsAttribute = $state('');
	mappings = $state<SSORoleMapping[]>([]);
	syncRoles = $state(false);

	secondFactor = $state<SSOSecondFactor>('local');
	acceptedAmr = $state('mfa');
	mfaContexts = $state('');

	accepted = $derived(
		this.protocol === 'oidc' ? splitList(this.acceptedAmr) : splitList(this.mfaContexts)
	);

	missing = $derived.by((): Missing | null => {
		if (this.name.trim() === '') return { text: 'Give the connection a name.', tab: 'provider' };
		if (this.protocol === 'oidc' && (this.issuer.trim() === '' || this.clientId.trim() === ''))
			return { text: 'Give the provider’s issuer and client ID.', tab: 'provider' };
		if (this.protocol === 'saml' && this.metadataUrl.trim() === '' && this.metadata.trim() === '')
			return { text: 'Give the provider’s metadata, by its address or pasted.', tab: 'provider' };
		if (this.domains.length === 0)
			return {
				text: 'Add the organisation’s email domain: a connection signs in only the people at its domains.',
				tab: 'domains'
			};
		if (this.limitApplications && this.applications.length === 0)
			return { text: 'Choose the applications it signs people in to.', tab: 'access' };
		if (this.secondFactor === 'provider' && this.accepted.length === 0)
			return {
				text:
					this.protocol === 'oidc'
						? 'List an amr value that counts as the provider’s second factor.'
						: 'List an authentication context that counts as the provider’s second factor.',
				tab: 'access'
			};
		return null;
	});

	/** What was last read or saved, to tell whether anything was changed. */
	private saved = $state('');
	dirty = $derived(JSON.stringify(this.toInput(false)) !== this.saved);

	constructor(from: SSOConnection | null = null) {
		this.fill(from);
	}

	fill(from: SSOConnection | null): void {
		this.protocol = from?.protocol ?? 'oidc';
		this.name = from?.name ?? '';
		this.slug = from?.slug ?? '';
		this.issuer = from?.issuer ?? '';
		this.clientId = from?.client_id ?? '';
		this.clientSecret = '';
		this.clientAuth = from?.client_auth ?? 'client_secret';
		this.scopes = (from?.scopes ?? []).join(' ');
		this.metadataUrl = from?.metadata_url ?? '';
		this.metadata = from?.metadata_url ? '' : (from?.metadata ?? '');
		this.nameIdFormat = from?.name_id_format ?? 'email';
		this.signRequests = from?.sign_requests ?? false;
		this.assumeEmailVerified = from?.assume_email_verified ?? false;
		this.domains = [...(from?.domains ?? [])];
		this.enforceDomains = from?.enforce_domains ?? false;
		this.showOnLogin = from?.show_on_login ?? true;
		this.limitApplications = from?.limit_applications ?? false;
		this.applications = [...(from?.applications ?? [])];
		this.sessionLifetimeHours = from?.session_lifetime_hours ?? 0;
		this.matching = from?.matching ?? 'link';
		this.createUsers = from?.create_users ?? true;
		this.syncProfile = from?.sync_profile ?? true;
		this.emailAttribute = from?.email_attribute ?? '';
		this.firstNameAttribute = from?.first_name_attribute ?? '';
		this.lastNameAttribute = from?.last_name_attribute ?? '';
		this.groupsAttribute = from?.groups_attribute ?? '';
		this.mappings = (from?.role_mappings ?? []).map((mapping) => ({ ...mapping }));
		this.syncRoles = from?.sync_roles ?? false;
		this.secondFactor = from?.second_factor ?? 'local';
		this.acceptedAmr = (from?.accepted_amr ?? ['mfa']).join(' ');
		this.mfaContexts = (from?.mfa_contexts ?? []).join('\n');
		this.saved = JSON.stringify(this.toInput(false));
	}

	toInput(creating: boolean): SSOConnectionInput {
		const body: SSOConnectionInput = {
			name: this.name.trim(),
			domains: this.domains,
			enforce_domains: this.enforceDomains,
			show_on_login: this.showOnLogin,
			limit_applications: this.limitApplications,
			applications: this.applications,
			session_lifetime_hours: this.sessionLifetimeHours,
			matching: this.matching,
			create_users: this.createUsers,
			sync_profile: this.syncProfile,
			email_attribute: this.emailAttribute.trim(),
			first_name_attribute: this.firstNameAttribute.trim(),
			last_name_attribute: this.lastNameAttribute.trim(),
			groups_attribute: this.groupsAttribute.trim(),
			role_mappings: this.mappings.filter((mapping) => mapping.group.trim() !== ''),
			sync_roles: this.syncRoles,
			second_factor: this.secondFactor
		};

		if (creating) {
			body.protocol = this.protocol;
			// Sent, not left to the server: the addresses shown before creating
			// are the ones the connection gets.
			if (this.identifier) body.slug = this.identifier;
		}

		if (this.protocol === 'oidc') {
			body.issuer = this.issuer.trim();
			body.client_id = this.clientId.trim();
			body.scopes = this.scopeList();
			body.client_auth = this.clientAuth;
			if (this.clientAuth === 'client_secret' && this.clientSecret.trim())
				body.client_secret = this.clientSecret.trim();
			body.accepted_amr = splitList(this.acceptedAmr);
			body.assume_email_verified = this.assumeEmailVerified;
		} else {
			body.metadata_url = this.metadataUrl.trim();
			if (!this.metadataUrl.trim()) body.metadata = this.metadata.trim();
			body.name_id_format = this.nameIdFormat;
			body.sign_requests = this.signRequests;
			body.mfa_contexts = splitList(this.mfaContexts);
		}

		return body;
	}

	toTest(): SSOTestInput {
		return {
			protocol: this.protocol,
			issuer: this.issuer.trim(),
			scopes: this.scopeList(),
			metadata_url: this.metadataUrl.trim(),
			metadata: this.metadataUrl.trim() ? undefined : this.metadata.trim()
		};
	}

	private scopeList(): string[] {
		return this.scopes.split(/\s+/).filter(Boolean);
	}
}

function splitList(typed: string): string[] {
	return [...new Set(typed.split(/\s+/).filter((value) => value !== ''))];
}

export function identifierFrom(typed: string, name: string): string {
	let slug = typed.trim().toLowerCase();
	if (slug === '') {
		slug = name
			.toLowerCase()
			.replace(/[^a-z0-9]+/g, '-')
			.replace(/^-+|-+$/g, '');
	}
	if (slug.length > 64) slug = slug.slice(0, 64).replace(/-+$/, '');
	return slug;
}
