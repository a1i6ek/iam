import type {
	Role,
	SSOConnection,
	SSOConnectionInput,
	SSODomainProof,
	SSORoleMapping
} from '#lib/api/index.js';
import { certificateExpiring } from './certificate';
import type { SSOTab } from './form.svelte';

type Tone = 'success' | 'warning' | 'neutral' | 'danger';

export type State = { label: string; tone: Tone };

export const provedDomains = (connection: SSOConnection) =>
	connection.domain_proofs.filter((proof) => proof.proved).map((proof) => proof.domain);

/** Whether a connection signs anybody in: on is not enough without a domain
    proved. */
export function stateOf(connection: SSOConnection): State {
	if (provedDomains(connection).length === 0)
		return { label: 'Waiting for a domain', tone: connection.is_enabled ? 'warning' : 'neutral' };
	return connection.is_enabled
		? { label: 'On', tone: 'success' }
		: { label: 'Off', tone: 'neutral' };
}

export function domainState(proof: SSODomainProof | undefined): State {
	if (!proof) return { label: 'Not saved yet', tone: 'neutral' };
	if (!proof.proved) return { label: 'Not proved', tone: 'warning' };
	return proof.missing_since
		? { label: 'Record missing', tone: 'danger' }
		: { label: 'Proved', tone: 'success' };
}

export type Problem = { short: string; text: string; tab: SSOTab };

/** What an administrator should look at before it stops people signing in. */
export function problemsOf(connection: SSOConnection, now: Date = new Date()): Problem[] {
	const problems: Problem[] = [];

	const missing = connection.domain_proofs
		.filter((proof) => proof.missing_since)
		.map((proof) => proof.domain);
	if (missing.length > 0)
		problems.push({
			short: 'DNS record missing',
			text: `The DNS record that proves ${missing.join(', ')} is gone. Sign-in still works. Put the record back, or remove the domain if the organisation no longer holds it.`,
			tab: 'domains'
		});
	if (certificateExpiring(connection, now))
		problems.push({
			short: 'Certificate expiring',
			text: 'The provider’s signing certificate is about to expire, and sign-in stops when it does. Read its metadata again once the provider has a new one.',
			tab: 'provider'
		});
	if (connection.metadata_error)
		problems.push({
			short: 'Metadata read failed',
			text: 'The provider’s metadata could not be read. The last copy is still used.',
			tab: 'provider'
		});

	return problems;
}

export type Step = { title: string; description: string; done: boolean; tab?: SSOTab };

export function setupSteps(connection: SSOConnection): Step[] {
	const proved = provedDomains(connection).length > 0;

	return [
		{
			title: 'Connect the provider',
			description: 'Register this server there, and give its settings here.',
			done:
				connection.protocol === 'saml'
					? Boolean(connection.identity_provider)
					: connection.issuer !== '' &&
						connection.client_id !== '' &&
						(connection.has_client_secret || connection.client_auth === 'private_key_jwt'),
			tab: 'provider'
		},
		{
			title: 'Prove a domain',
			description:
				'The organisation publishes a DNS record. Nobody signs in at a domain before that.',
			done: proved,
			tab: 'domains'
		},
		{
			title: 'Turn it on',
			description: proved
				? 'People at the proved domains can then sign in through it.'
				: 'It signs people in once a domain is proved.',
			done: connection.is_enabled
		}
	];
}

/** Whether a change takes something from people who are signed in now: they may
    keep it until their session ends, unless they are signed out as it is saved. */
export function takesAway(before: SSOConnection, input: SSOConnectionInput): boolean {
	if (!before.is_enabled) return false;

	return (
		Boolean(input.enforce_domains && !before.enforce_domains) ||
		before.domains.some((domain) => input.domains && !input.domains.includes(domain)) ||
		narrowsApplications(before, input) ||
		shortens(before.session_lifetime_hours, input.session_lifetime_hours ?? 0)
	);
}

function narrowsApplications(before: SSOConnection, input: SSOConnectionInput): boolean {
	if (!input.limit_applications) return false;
	return (
		!before.limit_applications ||
		before.applications.some((id) => !(input.applications ?? []).includes(id))
	);
}

const shortens = (before: number, after: number) => after !== 0 && (before === 0 || after < before);

const lifetimes = [
	{ value: '0', label: 'As long as the login flow lets it' },
	{ value: '1', label: 'One hour' },
	{ value: '8', label: 'Eight hours' },
	{ value: '12', label: 'Twelve hours', description: 'Signs in again each working day' },
	{ value: '24', label: 'One day' },
	{ value: '168', label: 'One week' },
	{ value: '720', label: 'Thirty days' }
];

export function lifetimeOptions(hours: number) {
	return lifetimes.some((one) => one.value === String(hours))
		? lifetimes
		: [...lifetimes, { value: String(hours), label: `${hours} hours` }];
}

export const lifetimeLabel = (hours: number) =>
	lifetimeOptions(hours).find((one) => one.value === String(hours))?.label ?? '';

/** The roles a connection may be made to give: all but those kept from single
    sign-on and those that include one. One already mapped stays listed. */
export function givableRoles(roles: Role[], mappings: SSORoleMapping[]): Role[] {
	const excluded = new Set(roles.filter((role) => role.sso_excluded).map((role) => role.id));
	const mapped = new Set(mappings.map((mapping) => mapping.role_id));

	return roles.filter(
		(role) =>
			mapped.has(role.id) ||
			!(excluded.has(role.id) || role.inherited_roles.some((one) => excluded.has(one.id)))
	);
}
