import { expect, test, type Page } from '@playwright/test';
import { Admin } from '../../lib/admin.ts';
import { spaUrl, websiteUrl } from '../../lib/environment.ts';
import { newEmail } from '../../lib/iam.ts';
import { signInWithCode, signInWithPassword } from '../../lib/pages.ts';

/** The two web apps: the same pages, so the same checks. */
const apps = [
	{
		name: 'website (sveltekit, on go-api)',
		url: websiteUrl,
		signIn: (page: Page) => page.getByRole('link', { name: 'Sign in' }).click(),
	},
	{
		name: 'single-page app (react-tanstack, on spring-boot-api)',
		url: spaUrl,
		signIn: (page: Page) => page.getByRole('button', { name: 'Sign in' }).click(),
	},
];

const open = (page: Page, name: string) => page.getByRole('link', { name, exact: true }).click();
const section = (page: Page, heading: string) =>
	page.locator('section').filter({ has: page.getByRole('heading', { name: heading, exact: true }) });

for (const app of apps) {
	test.describe(app.name, () => {
		test('signs a new person in, shows who they are and what they may do, and signs out', async ({
			page,
		}) => {
			const email = newEmail();
			await page.goto(app.url);
			await app.signIn(page);
			await signInWithCode(page, email);

			await expect(page).toHaveURL(`${app.url}/`);
			await expect(section(page, 'Permissions')).toContainText('yours: notes-user');
			await expect(page.getByText('✓ See your notes notes.read')).toBeVisible();
			await expect(page.getByText("✗ See and delete everyone's notes notes.manage")).toBeVisible();
			await expect(section(page, 'What the API sees (GET /api/me)')).toContainText(email);

			await page.getByRole('button', { name: 'Sign out' }).click();
			await expect(page).toHaveURL(new RegExp(`^${app.url}/`));
			await expect(page.getByRole('heading', { name: 'Sign in with IAM' })).toBeVisible();

			// Signed out of IAM too: signing in asks who it is again.
			await app.signIn(page);
			await expect(page.getByRole('textbox', { name: 'Email' })).toBeVisible();
		});

		test('adds and deletes a note', async ({ page }) => {
			await page.goto(app.url);
			await app.signIn(page);
			await signInWithCode(page, newEmail());
			await open(page, 'Notes');
			await expect(page.getByText('No notes yet.')).toBeVisible();

			await page.getByLabel('Note').fill('Buy milk');
			await page.getByRole('button', { name: 'Add' }).click();
			const note = page.getByRole('listitem').filter({ hasText: 'Buy milk' });
			await expect(note).toBeVisible();

			await note.getByRole('button', { name: 'Delete' }).click();
			await expect(page.getByText('No notes yet.')).toBeVisible();
		});

		test("a moderator sees everyone's notes and deletes one", async ({ page, browser }) => {
			const text = `By an author ${newEmail()}`;
			const authors = await browser.newContext({ locale: 'en-US' });
			const author = await authors.newPage();
			await author.goto(app.url);
			await app.signIn(author);
			await signInWithCode(author, newEmail('author'));
			await open(author, 'Notes');
			await author.getByLabel('Note').fill(text);
			await author.getByRole('button', { name: 'Add' }).click();
			await expect(author.getByText(text)).toBeVisible();

			const email = newEmail('moderator');
			const password = 'a-long-password-1';
			const admin = await Admin.signIn();
			await admin.giveRole(await admin.createUser(email, password), 'notes-admin');

			await page.goto(app.url);
			await app.signIn(page);
			await signInWithPassword(page, email, password);
			await open(page, 'Notes');
			await expect(page.getByText("these are everyone's notes")).toBeVisible();
			await page
				.getByRole('listitem')
				.filter({ hasText: text })
				.getByRole('button', { name: 'Delete' })
				.click();
			await expect(page.getByText(text)).toBeHidden();

			await author.reload();
			await expect(author.getByText('No notes yet.')).toBeVisible();
			await authors.close();
		});

		test('manages the account: the name, the sessions, and deleting it', async ({ page }) => {
			await page.goto(app.url);
			await app.signIn(page);
			await signInWithCode(page, newEmail());
			await open(page, 'Account');

			await page.getByLabel('First name').fill('Ada');
			await page.getByLabel('Last name').fill('Lovelace');
			await page.getByRole('button', { name: 'Save' }).click();
			await expect(page.getByText('Saved.')).toBeVisible();
			await page.reload();
			await expect(page.getByLabel('First name')).toHaveValue('Ada');

			await expect(section(page, 'Where you are signed in')).toContainText('this one');
			await expect(section(page, 'Apps with access').getByRole('button', { name: 'Remove' })).toHaveCount(1);

			await page.getByRole('button', { name: 'Delete my account' }).click();
			await expect(page.getByText('Your account will be deleted on')).toBeVisible();
			await page.getByRole('button', { name: 'Keep my account' }).click();
			await expect(page.getByRole('button', { name: 'Delete my account' })).toBeVisible();
		});

		test('a new password signs the person out, and the old one no longer works', async ({ page }) => {
			const email = newEmail();
			const [old, changed] = ['the-old-password-1', 'the-new-password-2'];
			await (await Admin.signIn()).createUser(email, old);
			await page.goto(app.url);
			await app.signIn(page);
			await signInWithPassword(page, email, old);
			await open(page, 'Account');

			const password = section(page, 'Password');
			await password.getByLabel('Current password').fill('not-the-password');
			await password.getByLabel('New password').fill(changed);
			await password.getByRole('button', { name: 'Change password' }).click();
			await expect(page.locator('.error')).not.toBeEmpty();

			await password.getByLabel('Current password').fill(old);
			await password.getByLabel('New password').fill(changed);
			await password.getByRole('button', { name: 'Change password' }).click();
			await expect(page.getByRole('heading', { name: 'Sign in with IAM' })).toBeVisible();

			await page.context().clearCookies();
			await app.signIn(page);
			await signInWithPassword(page, email, old);
			await expect(page.getByRole('alert')).toBeVisible();
			await page.getByLabel('Password', { exact: true }).fill(changed);
			await page.getByRole('button', { name: 'Continue', exact: true }).click();
			await expect(page).toHaveURL(`${app.url}/`);
		});

		test('a sign-in the person did not start is refused', async ({ page }) => {
			await page.goto(`${app.url}/${app.url === spaUrl ? '' : 'auth/'}callback?code=stolen&state=forged`);
			await expect(page.getByText('Permissions')).toBeHidden();
			await page.goto(app.url);
			await expect(page.getByRole('heading', { name: 'Sign in with IAM' })).toBeVisible();
		});
	});
}

test('single sign-on: signed in to one app, the other asks nothing', async ({ page }) => {
	const email = newEmail();
	await page.goto(websiteUrl);
	await page.getByRole('link', { name: 'Sign in' }).click();
	await signInWithCode(page, email);
	await expect(page).toHaveURL(`${websiteUrl}/`);

	await page.goto(spaUrl);
	await page.getByRole('button', { name: 'Sign in' }).click();
	await expect(page).toHaveURL(`${spaUrl}/`);
	await expect(section(page, 'What the API sees (GET /api/me)')).toContainText(email);
});

test("the website's tokens never reach the browser", async ({ page, context }) => {
	const bodies: Promise<string>[] = [];
	page.on('response', (response) => {
		if (response.url().startsWith(websiteUrl) && response.status() < 300)
			bodies.push(response.text().catch(() => ''));
	});
	await page.goto(websiteUrl);
	await page.getByRole('link', { name: 'Sign in' }).click();
	await signInWithCode(page, newEmail());
	await open(page, 'Account');
	await expect(page.getByLabel('First name')).toBeVisible();

	const session = (await context.cookies(websiteUrl)).find((cookie) => cookie.name === 'session');
	expect(session).toMatchObject({ httpOnly: true, sameSite: 'Lax' });
	const seen =
		(await Promise.all(bodies)).join('') +
		(await page.evaluate(
			() => JSON.stringify(localStorage) + JSON.stringify(sessionStorage) + document.cookie,
		));
	// A JWT starts so: {"alg":…
	expect(seen).not.toContain('eyJhbGciOi');
});

test('the single-page app keeps its tokens for the tab alone', async ({ page, context }) => {
	await page.goto(spaUrl);
	await page.getByRole('button', { name: 'Sign in' }).click();
	await signInWithCode(page, newEmail());
	await expect(page).toHaveURL(`${spaUrl}/`);

	expect(await page.evaluate(() => JSON.stringify(sessionStorage))).toContain('access_token');
	expect(await page.evaluate(() => JSON.stringify(localStorage))).not.toContain('access_token');
	const cookies = await context.cookies(spaUrl);
	expect(
		cookies
			.filter((cookie) => !cookie.httpOnly)
			.map((cookie) => cookie.value)
			.join(),
	).not.toContain('eyJ');
	expect(page.url()).not.toContain('code=');
});
