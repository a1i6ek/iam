// @vitest-environment jsdom
import { flushSync, mount, unmount } from 'svelte';
import { expect, it, vi } from 'vitest';
import '#lib/testing/a11y.js';
import { ApiError } from '#lib/api/index.js';

const phoneCode = vi.hoisted(() => vi.fn());

vi.mock('#lib/api/index.js', async (original) => ({
	...(await original<typeof import('#lib/api/index.js')>()),
	signIn: { phoneCode }
}));

const { default: PhoneCodeForm } = await import('./PhoneCodeForm.svelte');

it('sends someone whose company requires its own sign-in there, not back to the code', async () => {
	phoneCode.mockRejectedValue(
		new ApiError(403, 'Use your company account.', 'sso_required', { slug: 'acme', name: 'Acme' })
	);
	const onsso = vi.fn();
	const onsignedin = vi.fn();
	const target = document.createElement('main');
	document.body.append(target);
	const mounted = mount(PhoneCodeForm, {
		target,
		props: {
			challenge: {
				attempts_left: 5,
				channel: 'telegram',
				channels: ['telegram'],
				code_length: 6,
				expires_at: '',
				handle: 'h',
				phone: '+996 *** *** 456',
				resend_after: 30
			},
			application: null,
			organization: null,
			onsignedin,
			onrestart: () => {},
			onsso,
			onchange: () => {}
		}
	});

	const input = target.querySelector<HTMLInputElement>('input[autocomplete="one-time-code"]')!;
	input.value = '123456';
	input.dispatchEvent(new Event('input', { bubbles: true }));
	flushSync();

	await vi.waitFor(() => expect(onsso).toHaveBeenCalledWith({ slug: 'acme', name: 'Acme' }));
	expect(onsignedin).not.toHaveBeenCalled();

	void unmount(mounted);
	target.remove();
});
