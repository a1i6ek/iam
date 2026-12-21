import { describe, expect, it } from 'vitest';
import type { SocialProvider, SocialSpec } from '#lib/api/index.js';
import { missingFrom } from './providers';

const spec = (fields: Partial<SocialSpec>): SocialSpec => ({
	app_tokens: false,
	authorize_url: '',
	custom: false,
	docs: '',
	kind: 'google',
	label: 'Google',
	public_exchange: false,
	scopes: [],
	signed_secret: false,
	token_auth: 'post',
	token_url: '',
	userinfo_url: '',
	...fields
});

const provider = (fields: Partial<SocialProvider>) =>
	({
		has_client_secret: false,
		has_private_key: false,
		team_id: '',
		key_id: '',
		...fields
	}) as SocialProvider;

describe('what a provider still needs', () => {
	it.each([
		[
			'a secret, for a kind that trades its code with one',
			spec({}),
			provider({}),
			'no client secret'
		],
		['nothing, once the secret is in', spec({}), provider({ has_client_secret: true }), ''],
		[
			'nothing, for VK ID, which trades its code without one',
			spec({ kind: 'vk', public_exchange: true }),
			provider({}),
			''
		],
		[
			'a signing key, for Apple',
			spec({ kind: 'apple', signed_secret: true }),
			provider({}),
			'no signing key'
		]
	])('says %s', (_case, kind, record, missing) => {
		expect(missingFrom(record, kind)).toBe(missing);
	});
});
