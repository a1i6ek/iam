import { describe, expect, it } from 'vitest';
import { androidApps, androidLines, blank, scopes } from './applications';
import { ApplicationForm, unusedChoices } from './form.svelte';
import { lifetimeChoices, lifetimeMinutes } from '#lib/utils/lifetime.js';

function filled(profile: Parameters<typeof blank>[0] = 'web'): ApplicationForm {
	const form = new ApplicationForm();
	form.fill({ ...blank(profile), name: ' Shop ', description: ' A shop ' });
	return form;
}

describe('ApplicationForm', () => {
	it('edits lifetimes in minutes and days and sends seconds', () => {
		const form = filled();
		expect([form.accessMinutes, form.idMinutes, form.refreshIdleDays]).toEqual(['10', '60', '180']);

		form.accessMinutes = '15';
		form.refreshIdleDays = '30';

		expect(form.toInput()).toMatchObject({
			access_token_lifetime: 15 * 60,
			id_token_lifetime: 60 * 60,
			refresh_token_idle_lifetime: 30 * 24 * 60 * 60
		});
	});

	describe('the access token lifetime presets', () => {
		const tests: { name: string; preset: string; want: number }[] = [
			{ name: '5 min', preset: '5', want: 5 * 60 },
			{ name: '10 min', preset: '10', want: 10 * 60 },
			{ name: '30 min', preset: '30', want: 30 * 60 },
			{ name: '1 hour', preset: '60', want: 60 * 60 },
			{ name: 'custom, as typed', preset: 'custom', want: 45 * 60 }
		];

		for (const { name, preset, want } of tests) {
			it(`saves ${name} in seconds`, () => {
				const form = filled();
				form.accessMinutes = lifetimeMinutes(preset, '45');
				expect(form.toInput().access_token_lifetime).toBe(want);
			});
		}

		it('starts a new app at 10 minutes, the default', () =>
			expect(filled().toInput().access_token_lifetime).toBe(10 * 60));
	});

	describe('a machine app', () => {
		it('is offered nothing past 15 minutes', () => {
			const form = filled('machine');
			const minutes = lifetimeChoices(form.maxAccessMinutes)
				.map((choice) => Number(choice.value))
				.filter((value) => !Number.isNaN(value));
			expect(minutes).toEqual([5, 10]);
		});

		it.each(['5', '10', '15', '30', '60', '90'])('saves %s minutes as 15 at most', (typed) => {
			const form = filled('machine');
			form.accessMinutes = typed;
			expect(form.toInput().access_token_lifetime).toBeLessThanOrEqual(15 * 60);
		});
	});

	it.each(['web', 'spa', 'native', 'desktop'] as const)(
		'keeps a new %s app signed in for six months unused',
		(profile) => {
			expect(filled(profile).toInput().refresh_token_idle_lifetime).toBe(180 * 24 * 60 * 60);
		}
	);

	it('offers the days the API set among the unused choices', () => {
		expect(unusedChoices('180').map((choice) => choice.value)).toEqual([
			'7',
			'30',
			'90',
			'180',
			'365'
		]);
		expect(unusedChoices('45').at(-1)).toEqual({ value: '45', label: '45 days' });
	});

	it('sends one redirect URI a line, blank lines left out', () => {
		const form = filled();
		form.redirects = ' https://shop.test/a \n\n https://shop.test/b';

		expect(form.toInput().redirect_uris).toEqual(['https://shop.test/a', 'https://shop.test/b']);
	});

	it('sends the back-channel logout URI trimmed, and none for a new application', () => {
		const form = filled();
		expect(form.toInput().backchannel_logout_uri).toBe('');

		form.input.backchannel_logout_uri = ' https://shop.test/logout ';
		expect(form.toInput().backchannel_logout_uri).toBe('https://shop.test/logout');
	});

	it('trims the name and description', () =>
		expect(filled().toInput()).toMatchObject({ name: 'Shop', description: 'A shop' }));

	it('never sends how the application authenticates, nor its profile', () => {
		const form = filled('web');
		const sent = form.toInput();

		expect(sent).not.toHaveProperty('token_auth_method');
		expect(sent).not.toHaveProperty('jwks');
		expect(sent).not.toHaveProperty('jwks_uri');
		expect(sent).not.toHaveProperty('profile');
	});

	it('sends settings alone, never what the server keeps about the application', () => {
		const form = new ApplicationForm();
		form.fill({
			...blank('web'),
			id: 'app-1',
			client_id: 'abc123',
			has_secret: true,
			secret_hint: 'wxyz',
			issuer: 'https://id.example.com',
			last_used_at: null,
			login_flow_id: null
		} as unknown as Parameters<typeof form.fill>[0]);
		const sent = form.toInput();

		for (const key of ['id', 'client_id', 'has_secret', 'secret_hint', 'issuer', 'last_used_at']) {
			expect(sent).not.toHaveProperty(key);
		}
		expect(sent.login_flow_id).toBe('');
	});

	it('sends no origins for a service', () => {
		const form = filled('machine');
		form.origins = 'https://shop.test';

		expect(form.machine).toBe(true);
		expect(form.toInput().allowed_origins).toEqual([]);
	});

	it('adds a grant once and takes it away', () => {
		const form = filled();
		form.setGrant('refresh_token', true);
		expect(form.input.grant_types).toEqual(['authorization_code', 'refresh_token']);

		form.setGrant('refresh_token', false);
		expect(form.input.grant_types).toEqual(['authorization_code']);
	});

	it('is ready once it has a name', () => {
		const form = new ApplicationForm();
		expect(form.ready).toBe(false);

		form.input.name = 'Shop';
		expect(form.ready).toBe(true);
	});
});

describe('Android builds as typed', () => {
	const fingerprint =
		'14:6d:e9:83:c5:73:06:50:d8:ee:b9:95:2f:34:fc:64:16:a0:83:42:e6:1d:be:a8:8a:04:96:b2:3f:cf:44:e5';

	it('reads a package and its fingerprints from each line, in capitals', () => {
		expect(
			androidApps(`com.example.app ${fingerprint}, ${fingerprint}\n\n com.example.beta`)
		).toEqual([
			{
				package_name: 'com.example.app',
				sha256_cert_fingerprints: [fingerprint.toUpperCase(), fingerprint.toUpperCase()]
			},
			{ package_name: 'com.example.beta', sha256_cert_fingerprints: [] }
		]);
	});

	it('writes them back one per line', () => {
		const text = `com.example.app ${fingerprint.toUpperCase()}`;
		expect(androidLines(androidApps(text))).toBe(text);
	});
});

describe('scopes offered', () => {
	it('lists every OpenID Connect scope the server takes (model.Scopes), phone included', () => {
		expect(scopes.map((scope) => scope.value)).toEqual([
			'openid',
			'profile',
			'email',
			'phone',
			'offline_access',
			'roles'
		]);
	});
});
