import { expect, test } from '@playwright/test';
import { Api } from '../../lib/api.ts';
import { apis, spaUrl } from '../../lib/environment.ts';
import { claims, newEmail, signIn } from '../../lib/iam.ts';

for (const { name, url } of apis) {
	test.describe(`${name}: which tokens it takes`, () => {
		test('answers health without a token, and nothing else', async () => {
			expect(await new Api(url).get('/api/health')).toMatchObject({ status: 200, body: { status: 'ok' } });

			for (const path of ['/api/me', '/api/notes', '/api/admin/notes', '/api/account']) {
				const refused = await new Api(url).get(path);
				expect(refused.status, path).toBe(401);
				expect(refused.challenge, path).toMatch(/^Bearer/);
			}
		});

		test("takes IAM's access token for it, and only that", async () => {
			const email = newEmail();
			const tokens = await signIn(email);
			const [header, payload, signature] = tokens.access_token.split('.') as [string, string, string];
			const forged = Buffer.from(
				JSON.stringify({ ...claims(tokens.access_token), scope: 'notes.manage' }),
			).toString('base64url');
			const forAnother = await signIn(email, { resource: null, scope: 'openid profile email' });

			expect((await new Api(url, tokens.access_token).get('/api/me')).status).toBe(200);

			for (const [what, token] of [
				['not a token', 'not-a-token'],
				['an ID token', tokens.id_token],
				['a refresh token', tokens.refresh_token],
				['a token for another audience', forAnother.access_token],
				['claims changed after signing', `${header}.${forged}.${signature}`],
				['no signature', `${header}.${payload}.`],
			] as const) {
				const refused = await new Api(url, token).get('/api/me');
				expect(refused.status, what).toBe(401);
				expect(refused.challenge, what).toContain('invalid_token');
			}
		});

		test('lets the single-page app call it from its own origin, and no other', async () => {
			const preflight = (origin: string) =>
				fetch(`${url}/api/notes`, {
					method: 'OPTIONS',
					headers: {
						Origin: origin,
						'Access-Control-Request-Method': 'POST',
						'Access-Control-Request-Headers': 'authorization,content-type',
					},
				});
			const allowed = await preflight(spaUrl);
			expect(allowed.headers.get('access-control-allow-origin')).toBe(spaUrl);
			expect(allowed.headers.get('access-control-allow-credentials')).not.toBe('true');

			const refused = await preflight('https://evil.example');
			expect(refused.headers.get('access-control-allow-origin')).toBeNull();
		});
	});
}
