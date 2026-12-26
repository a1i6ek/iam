import type { Application, LoginOptions } from '#lib/api/index.js';

export type WaysIn = {
	code: boolean;
	password: boolean;
	email: boolean;
	phone: boolean;
	social: boolean;
	/** Passkeys are added where two-step verification is offered, so that is
	    where they sign in. */
	passkey: boolean;
	/** A new address or number signs up by its code as it is typed: the page
	    says "sign in or sign up", with no sign-up link. */
	signsUpByCode: boolean;
	signUpLink: boolean;
};

export function waysIn(
	flow: LoginOptions,
	app: Pick<Application, 'allow_registration'> | null
): WaysIn {
	const has = (step: LoginOptions['steps'][number]) => flow.steps.includes(step);
	const code = has('email_code');
	const password = has('password');
	const phone = has('phone_code') && (flow.phone_channels ?? []).length > 0;
	const registration = flow.allow_registration && (app === null || app.allow_registration);

	return {
		code,
		password,
		email: code || password,
		phone,
		social: has('social'),
		passkey: has('totp'),
		signsUpByCode: registration && (code || phone),
		signUpLink: registration && password && !code && !phone
	};
}
