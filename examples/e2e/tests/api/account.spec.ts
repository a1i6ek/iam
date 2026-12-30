import { expect, test } from '@playwright/test';
import { Admin } from '../../lib/admin.ts';
import { Api } from '../../lib/api.ts';
import { apis, mobileApp } from '../../lib/environment.ts';
import { claims, newEmail, signIn, token } from '../../lib/iam.ts';

for (const { name, url } of apis) {
	test.describe(`${name}: the person's IAM account, by token exchange`, () => {
		test('shows the profile and changes the name', async () => {
			const email = newEmail();
			const tokens = await signIn(email);
			const api = new Api(url, tokens.access_token);

			expect(await api.get('/api/account')).toMatchObject({ status: 200, body: { user: { email } } });
			expect((await api.patch('/api/account', { first_name: 'Ada', last_name: 'Lovelace' })).status).toBe(
				200,
			);
			expect((await api.get('/api/account')).body.user).toMatchObject({
				first_name: 'Ada',
				last_name: 'Lovelace',
			});
			expect((await api.get('/api/me')).body.userinfo.name).toBe('Ada Lovelace');
			expect((await api.get('/api/account/connections')).body.connections).toEqual([]);
		});

		test('lists where they are signed in, and signs another place out', async () => {
			const email = newEmail();
			const here = await signIn(email);
			const elsewhere = await signIn(email);
			const api = new Api(url, here.access_token);

			const { body } = await api.get('/api/account/sessions');
			const current = body.sessions.filter((session: { current: boolean }) => session.current);
			expect(body.sessions).toHaveLength(2);
			expect(current).toMatchObject([{ id: claims(here.access_token).sid }]);

			const other = claims(elsewhere.access_token).sid;
			expect((await api.delete(`/api/account/sessions/${other}`)).status).toBeLessThan(300);
			expect((await api.get('/api/account/sessions')).body.sessions).toHaveLength(1);

			// IAM ended it, so its refresh token is dead and its access token opens no account.
			const refused = await token({ grant_type: 'refresh_token', refresh_token: elsewhere.refresh_token });
			expect(refused.status).toBe(400);
			expect(await new Api(url, elsewhere.access_token).get('/api/account')).toMatchObject({
				status: 401,
				body: { error: 'invalid_token' },
			});
		});

		test('lists the apps with access, and takes one away', async () => {
			const tokens = await signIn(newEmail());
			const api = new Api(url, tokens.access_token);

			const { body } = await api.get('/api/account/applications');
			expect(body.applications).toMatchObject([
				{ client_id: mobileApp.IAM_CLIENT_ID, name: 'Examples Flutter' },
			]);

			expect((await api.delete(`/api/account/applications/${mobileApp.IAM_CLIENT_ID}`)).status).toBeLessThan(
				300,
			);
			const refused = await token({ grant_type: 'refresh_token', refresh_token: tokens.refresh_token });
			expect(refused.status).toBe(400);
		});

		test('changes the password, which IAM checks and which ends the old tokens', async () => {
			const email = newEmail();
			const [old, changed] = ['the-old-password-1', 'the-new-password-2'];
			await (await Admin.signIn()).createUser(email, old);
			const tokens = await signIn(email, { password: old });
			const api = new Api(url, tokens.access_token);

			const wrong = await api.post('/api/account/password', {
				current_password: 'not-the-password',
				new_password: changed,
			});
			expect(wrong.status).toBeGreaterThanOrEqual(400);
			expect(wrong.body.detail).toBeTruthy();

			const done = await api.post('/api/account/password', { current_password: old, new_password: changed });
			expect(done.status).toBeLessThan(300);

			const refused = await token({ grant_type: 'refresh_token', refresh_token: tokens.refresh_token });
			expect(refused.status).toBe(400);
			await expect(signIn(email, { password: old })).rejects.toThrow('invalid_credentials');
			expect((await signIn(email, { password: changed })).access_token).toBeTruthy();
		});

		test('deletes the account in a week, unless the person keeps it', async () => {
			const api = new Api(url, (await signIn(newEmail())).access_token);

			expect((await api.delete('/api/account')).status).toBe(200);
			const { delete_after } = (await api.get('/api/account')).body.user;
			const days = (Date.parse(delete_after) - Date.now()) / 86_400_000;
			expect(days).toBeGreaterThan(6.9);
			expect(days).toBeLessThan(7.1);

			expect((await api.delete('/api/account/deletion')).status).toBeLessThan(300);
			expect((await api.get('/api/account')).body.user.delete_after).toBeNull();
		});

		test('a blocked person is refused at once', async () => {
			const email = newEmail();
			const tokens = await signIn(email);
			const api = new Api(url, tokens.access_token);
			expect((await api.get('/api/account')).status).toBe(200);

			const admin = await Admin.signIn();
			await admin.block(await admin.userId(email));

			expect(await api.get('/api/account')).toMatchObject({ status: 401, body: { error: 'invalid_token' } });
			await expect(signIn(email)).rejects.toThrow('account_blocked');
		});
	});
}
