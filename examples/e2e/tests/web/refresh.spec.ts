import { expect, test } from '@playwright/test';
import { Admin } from '../../lib/admin.ts';
import { spaUrl, websiteUrl } from '../../lib/environment.ts';
import { newEmail } from '../../lib/iam.ts';
import { signInWithCode } from '../../lib/pages.ts';

// The apps refresh a token shortly before it runs out. With short-lived
// tokens that comes after half a minute, which these tests wait for: slow, but
// a refresh that fails signs everybody out ten minutes after they arrive.
const untilRefresh = 32_000;
test.describe.configure({ timeout: 75_000 });

test.beforeAll(async () => {
	const admin = await Admin.signIn();
	await admin.setTokenLifetime('Examples SvelteKit', 60); // refreshed 30 seconds early
	await admin.setTokenLifetime('Examples React', 90); // refreshed a minute early
});

const notes = 'See your notes notes.read';

for (const app of [
	{ name: 'website', url: websiteUrl, role: 'link' as const },
	{ name: 'single-page app', url: spaUrl, role: 'button' as const },
]) {
	test(`the ${app.name} refreshes its token, which then holds what the person may do now`, async ({
		page,
	}) => {
		const email = newEmail();
		await page.goto(app.url);
		await page.getByRole(app.role, { name: 'Sign in' }).click();
		await signInWithCode(page, email);
		await expect(page.getByText(`✓ ${notes}`)).toBeVisible();

		const admin = await Admin.signIn();
		await admin.takeRole(await admin.userId(email), 'notes-user');
		await page.reload();
		await expect(page.getByText(`✓ ${notes}`)).toBeVisible();

		await page.waitForTimeout(untilRefresh);
		await page.reload();
		await expect(page.getByText(`✗ ${notes}`)).toBeVisible();
	});
}

test('the website signs out a person whose account was blocked', async ({ page }) => {
	const email = newEmail();
	await page.goto(websiteUrl);
	await page.getByRole('link', { name: 'Sign in' }).click();
	await signInWithCode(page, email);
	await expect(page).toHaveURL(`${websiteUrl}/`);

	const admin = await Admin.signIn();
	await admin.block(await admin.userId(email));

	await page.waitForTimeout(untilRefresh);
	await page.reload();
	await expect(page.getByRole('heading', { name: 'Sign in with IAM' })).toBeVisible();
});
