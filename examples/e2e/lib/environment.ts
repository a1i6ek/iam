import { readFileSync } from 'node:fs';
import { join } from 'node:path';

function required(name: string): string {
	const value = process.env[name];
	if (!value) throw new Error(`${name} is not set: run the tests with examples/e2e/run.sh`);
	return value;
}

/** Where run.sh started everything. */
export const issuer = required('E2E_ISSUER');
export const adminUrl = required('E2E_ADMIN_URL');
export const websiteUrl = required('E2E_SVELTEKIT_URL');
export const spaUrl = required('E2E_REACT_URL');

/** The two protected APIs: they answer the same routes, the same way. */
export const apis = [
	{ name: 'go-api', url: required('E2E_GO_API_URL') },
	{ name: 'spring-boot-api', url: required('E2E_SPRING_API_URL') },
];

export const administrator = {
	username: required('E2E_ADMIN_EMAIL'),
	password: required('E2E_ADMIN_PASSWORD'),
};

/** The Flutter app's settings, as scripts/register-dev.sh wrote them. */
export const mobileApp = JSON.parse(readFileSync(join(required('E2E_SETTINGS'), 'flutter.json'), 'utf8')) as {
	IAM_CLIENT_ID: string;
	IAM_REDIRECT_URI: string;
	API_AUDIENCE: string;
};

/** In development mode IAM sends nothing, and every sign-in code is this. */
export const code = '000000';
