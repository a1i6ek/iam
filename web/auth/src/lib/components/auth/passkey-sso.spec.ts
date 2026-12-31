// @vitest-environment jsdom
import { flushSync, mount, unmount } from 'svelte';
import { expect, it, vi } from 'vitest';
import '#lib/testing/a11y.js';
import { ApiError } from '#lib/api/index.js';

const finishPasskey = vi.hoisted(() => vi.fn());

vi.mock('@simplewebauthn/browser', () => ({
	browserSupportsWebAuthn: () => true,
	browserSupportsWebAuthnAutofill: async () => false,
	startAuthentication: async () => ({ id: 'key' })
}));
vi.mock('#lib/api/index.js', async (original) => ({
	...(await original<typeof import('#lib/api/index.js')>()),
	signIn: { beginPasskey: async () => ({ handle: 'h', passkey: {} }), finishPasskey }
}));

const { default: PasskeySignIn } = await import('./PasskeySignIn.svelte');

it.each([
	['sso_required', { slug: 'acme', name: 'Acme' }, true],
	['passkey_sign_in_failed', {}, false]
])('a passkey refused with %s', async (code, params, toSSO) => {
	finishPasskey.mockRejectedValue(new ApiError(403, 'Refused.', code, params));
	const [onsso, onerror, onsignedin] = [vi.fn(), vi.fn(), vi.fn()];
	const target = document.createElement('main');
	document.body.append(target);
	const mounted = mount(PasskeySignIn, {
		target,
		props: { request: null, onsignedin, onerror, onsso }
	});
	flushSync();

	target.querySelector('button')!.click();
	await vi.waitFor(() => expect(toSSO ? onsso : onerror).toHaveBeenCalledTimes(1));

	if (toSSO) expect(onsso).toHaveBeenCalledWith(params);
	expect(toSSO ? onerror : onsso).not.toHaveBeenCalled();
	expect(onsignedin).not.toHaveBeenCalled();

	void unmount(mounted);
	target.remove();
});
