import { expect, type Page } from '@playwright/test';
import { code, issuer } from './environment.ts';

/** On IAM's sign-in page: the address, then the code sent to it. */
export async function signInWithCode(page: Page, email: string) {
	await expect(page).toHaveURL(new RegExp(`^${issuer}/login`));
	await page.getByRole('textbox', { name: 'Email' }).fill(email);
	await page.getByRole('button', { name: 'Continue', exact: true }).click();
	// The page sends the code itself once its last digit is in.
	await page.getByRole('textbox', { name: 'Code' }).fill(code);
}

/** On IAM's sign-in page: the address, then the password in place of the code. */
export async function signInWithPassword(page: Page, email: string, password: string) {
	await expect(page).toHaveURL(new RegExp(`^${issuer}/login`));
	await page.getByRole('textbox', { name: 'Email' }).fill(email);
	await page.getByRole('button', { name: 'Continue', exact: true }).click();
	await page.getByRole('button', { name: 'Sign in with a password' }).click();
	await page.getByLabel('Password', { exact: true }).fill(password);
	await page.getByRole('button', { name: 'Continue', exact: true }).click();
}
