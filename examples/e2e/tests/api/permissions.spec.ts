import { expect, test } from '@playwright/test';
import { Admin } from '../../lib/admin.ts';
import { Api } from '../../lib/api.ts';
import { apis } from '../../lib/environment.ts';
import { claims, newEmail, refresh, signIn } from '../../lib/iam.ts';

const forbidden = { status: 403, body: { error: 'insufficient_scope' } };

for (const { name, url } of apis) {
	test.describe(`${name}: permissions`, () => {
		test('says who is calling: their claims, roles and profile', async () => {
			const email = newEmail();
			const tokens = await signIn(email);
			const { status, body } = await new Api(url, tokens.access_token).get('/api/me');

			const token = claims(tokens.access_token);
			expect(status).toBe(200);
			expect(body.token).toMatchObject({
				sub: token.sub,
				client_id: token.client_id,
				sid: token.sid,
				roles: ['notes-user'],
			});
			expect(body.userinfo).toMatchObject({ sub: token.sub, email, email_verified: true });
		});

		test('a new person keeps notes of their own, and cannot see or delete others', async () => {
			const ada = new Api(url, (await signIn(newEmail('ada'))).access_token);
			const grace = new Api(url, (await signIn(newEmail('grace'))).access_token);

			const added = await ada.post('/api/notes', { text: ' Buy milk ' });
			expect(added).toMatchObject({ status: 201, body: { text: 'Buy milk' } });
			expect(Object.keys(added.body).sort()).toEqual(['created_at', 'id', 'owner', 'text']);

			expect((await ada.get('/api/notes')).body.notes).toEqual([added.body]);
			expect((await grace.get('/api/notes')).body.notes).toEqual([]);
			expect(await grace.get('/api/admin/notes')).toMatchObject(forbidden);
			expect(await grace.delete(`/api/notes/${added.body.id}`)).toMatchObject(forbidden);

			expect((await ada.delete(`/api/notes/${added.body.id}`)).status).toBe(204);
			expect(await ada.delete(`/api/notes/${added.body.id}`)).toMatchObject({
				status: 404,
				body: { error: 'not_found' },
			});
		});

		test('an empty note is refused', async () => {
			const ada = new Api(url, (await signIn(newEmail())).access_token);
			expect(await ada.post('/api/notes', { text: '  ' })).toMatchObject({
				status: 400,
				body: { error: 'invalid_request' },
			});
		});

		test('an app gets only the permissions it asked for', async () => {
			const reader = await signIn(newEmail(), { scope: 'openid notes.read' });
			const api = new Api(url, reader.access_token);

			expect((await api.get('/api/notes')).status).toBe(200);
			const refused = await api.post('/api/notes', { text: 'no' });
			expect(refused).toMatchObject(forbidden);
			expect(refused.challenge).toContain('insufficient_scope');
			expect(await api.get('/api/account')).toMatchObject(forbidden);
		});

		test('a role given in IAM counts at the next sign-in, and one taken away ends at the next refresh', async () => {
			const author = new Api(url, (await signIn(newEmail('author'))).access_token);
			const { body: note } = await author.post('/api/notes', { text: 'Seen by a moderator' });

			const email = newEmail('moderator');
			let tokens = await signIn(email);
			expect(tokens.scope).not.toContain('notes.manage');

			const admin = await Admin.signIn();
			const moderator = await admin.userId(email);
			await admin.giveRole(moderator, 'notes-admin');
			// A refresh never adds a permission (RFC 6749, section 6).
			tokens = await refresh(tokens);
			expect(tokens.scope).not.toContain('notes.manage');
			tokens = await signIn(email);

			const api = new Api(url, tokens.access_token);
			expect((await api.get('/api/me')).body.token.roles).toContain('notes-admin');
			expect((await api.get('/api/admin/notes')).body.notes).toContainEqual(note);
			expect((await api.delete(`/api/notes/${note.id}`)).status).toBe(204);

			await admin.takeRole(moderator, 'notes-admin');
			tokens = await refresh(tokens);
			expect(await new Api(url, tokens.access_token).get('/api/admin/notes')).toMatchObject(forbidden);
		});
	});
}
