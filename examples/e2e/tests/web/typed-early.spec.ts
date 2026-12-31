import { expect, test } from '@playwright/test';
import { websiteUrl } from '../../lib/environment.ts';
import { newEmail } from '../../lib/iam.ts';
import { signInWithCode } from '../../lib/pages.ts';

// On a slow phone the sign-in page can be typed in before its scripts run.
test('what is typed before the sign-in page has started is kept', async ({ page }) => {
	let start = () => {};
	const started = new Promise<void>((resolve) => (start = resolve));
	await page.route('**/_app/**/*.js', async (route) => {
		await started;
		await route.continue();
	});

	const email = newEmail();
	// The website's own scripts wait too: its link works without them.
	await page.goto(websiteUrl, { waitUntil: 'commit' });
	await page.getByRole('link', { name: 'Sign in' }).click({ noWaitAfter: true });
	await page.getByRole('textbox', { name: 'Email' }).fill(email);
	await expect(page.getByRole('button', { name: 'Continue', exact: true })).toBeDisabled();
	start();

	await expect(page.getByRole('button', { name: 'Continue', exact: true })).toBeEnabled();
	await expect(page.getByRole('textbox', { name: 'Email' })).toHaveValue(email);
	await signInWithCode(page, email);
	await expect(page).toHaveURL(`${websiteUrl}/`);
});
