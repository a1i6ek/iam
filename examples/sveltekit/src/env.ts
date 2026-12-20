import { defineEnvVars } from '@sveltejs/kit/env';

function required(name: string) {
	return (value: string | undefined) => {
		if (!value) throw new Error(`${name} is not set: copy .env.example to .env`);
		return value;
	};
}

// Read when the server starts: .env in development (vite dev), the process's
// environment in production (npm start reads .env if there is one).
export const variables = defineEnvVars({
	/** The sign-in pages' address: IAM's issuer, as its discovery document names it. */
	IAM_ISSUER: { schema: required('IAM_ISSUER') },
	/** This app's client in IAM: a "Website" application. */
	IAM_CLIENT_ID: { schema: required('IAM_CLIENT_ID') },
	/** Shown once when the application was made, or rotated on its Connect tab. */
	IAM_CLIENT_SECRET: { schema: required('IAM_CLIENT_SECRET') },
	/** The API this app calls for the person (go-api or spring-boot-api). */
	API_URL: { schema: required('API_URL') },
	/** That API's identifier in IAM, asked for as resource: the aud of the access token. */
	API_AUDIENCE: { schema: required('API_AUDIENCE') },
	/** Seals the session cookie: 32 random bytes, base64 (openssl rand -base64 32). */
	SESSION_SECRET: { schema: required('SESSION_SECRET') }
});
