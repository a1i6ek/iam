import { describe, expect, it } from 'vitest';
import type { Role, SSOConnection, SSOConnectionInput, SSODomainProof } from '#lib/api/index.js';
import { domainState, givableRoles, problemsOf, setupSteps, stateOf, takesAway } from './state';

const proof = (over: Partial<SSODomainProof> = {}): SSODomainProof => ({
	checked_at: null,
	domain: 'acme.test',
	method: 'dns',
	missing_since: null,
	proved: true,
	record_name: '_x.acme.test',
	record_value: 'x=1',
	verified_at: null,
	...over
});

const connection = (over: Partial<SSOConnection> = {}): SSOConnection =>
	({
		protocol: 'oidc',
		issuer: 'https://idp.test',
		client_id: 'client',
		has_client_secret: true,
		is_enabled: true,
		domains: ['acme.test'],
		domain_proofs: [proof()],
		enforce_domains: false,
		limit_applications: false,
		applications: [],
		session_lifetime_hours: 0,
		metadata_error: '',
		...over
	}) as SSOConnection;

describe('stateOf', () => {
	it.each([
		['on, with a domain proved', {}, 'On'],
		['on, with none proved', { domain_proofs: [proof({ proved: false })] }, 'Waiting for a domain'],
		['off', { is_enabled: false }, 'Off']
	])('%s', (_, over, label) => expect(stateOf(connection(over)).label).toBe(label));
});

describe('domainState', () => {
	it.each([
		['listed and not saved', undefined, 'Not saved yet'],
		['waiting for its record', proof({ proved: false }), 'Not proved'],
		['proved', proof(), 'Proved'],
		['proved, its record gone', proof({ missing_since: '2026-12-01T00:00:00Z' }), 'Record missing']
	])('%s', (_, one, label) => expect(domainState(one).label).toBe(label));
});

describe('problemsOf', () => {
	it('is empty for a connection that works', () => expect(problemsOf(connection())).toEqual([]));

	it('names a domain whose record is gone, where it is set right', () => {
		const [problem] = problemsOf(
			connection({ domain_proofs: [proof({ missing_since: '2026-12-01T00:00:00Z' })] })
		);
		expect(problem?.tab).toBe('domains');
		expect(problem?.text).toContain('acme.test');
	});
});

describe('setupSteps', () => {
	const done = (over: Partial<SSOConnection>) =>
		setupSteps(connection(over)).map((step) => step.done);

	it('are ticked as they are done', () => {
		expect(done({})).toEqual([true, true, true]);
		expect(
			done({
				is_enabled: false,
				domain_proofs: [proof({ proved: false })],
				has_client_secret: false
			})
		).toEqual([false, false, false]);
	});

	it('need no secret of a connection that signs with a key', () =>
		expect(done({ has_client_secret: false, client_auth: 'private_key_jwt' })[0]).toBe(true));
});

describe('takesAway', () => {
	const cases: [string, Partial<SSOConnection>, SSOConnectionInput, boolean][] = [
		['nothing, by another name', {}, { domains: ['acme.test'] }, false],
		['nothing, by one more domain', {}, { domains: ['acme.test', 'b.test'] }, false],
		['by requiring it', {}, { enforce_domains: true }, true],
		[
			'nothing, by no longer requiring it',
			{ enforce_domains: true },
			{ enforce_domains: false },
			false
		],
		['by a domain removed', {}, { domains: ['b.test'] }, true],
		[
			'by a limit to some applications',
			{},
			{ limit_applications: true, applications: ['a'] },
			true
		],
		[
			'by an application removed',
			{ limit_applications: true, applications: ['a', 'b'] },
			{ limit_applications: true, applications: ['a'] },
			true
		],
		[
			'nothing, by one added',
			{ limit_applications: true, applications: ['a'] },
			{ limit_applications: true, applications: ['a', 'b'] },
			false
		],
		['by a shorter session', { session_lifetime_hours: 24 }, { session_lifetime_hours: 12 }, true],
		['by a first limit to it', {}, { session_lifetime_hours: 12 }, true],
		[
			'nothing, by lifting it',
			{ session_lifetime_hours: 24 },
			{ session_lifetime_hours: 0 },
			false
		],
		['nothing, while it is off', { is_enabled: false }, { domains: ['b.test'] }, false]
	];

	it.each(cases)('%s', (_, before, input, want) => {
		const kept = connection(before);
		const { domains, session_lifetime_hours } = kept;
		expect(takesAway(kept, { domains, session_lifetime_hours, ...input })).toBe(want);
	});
});

describe('givableRoles', () => {
	const role = (id: string, over: Partial<Role> = {}) =>
		({ id, name: id, sso_excluded: false, inherited_roles: [], ...over }) as unknown as Role;
	const owner = role('owner', { sso_excluded: true });
	const lead = role('lead', { inherited_roles: [{ id: 'owner', name: 'owner' }] } as Partial<Role>);
	const staff = role('staff');

	it('leaves out a role kept from single sign-on, and one that includes it', () =>
		expect(givableRoles([owner, lead, staff], [])).toEqual([staff]));

	it('keeps one already mapped in sight', () =>
		expect(givableRoles([owner, staff], [{ group: 'g', role_id: 'owner' }])).toEqual([
			owner,
			staff
		]));
});
