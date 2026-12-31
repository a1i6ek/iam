// @vitest-environment jsdom
import { flushSync, mount, tick, unmount } from 'svelte';
import { expect, it } from 'vitest';
import '#lib/testing/a11y.js';
import IdentifierField from './IdentifierField.svelte';

it('formats a number as it is typed, and leaves an address alone', async () => {
	const target = document.createElement('main');
	document.body.append(target);
	const mounted = mount(IdentifierField, {
		target,
		props: { label: 'Phone number or email', value: '', accepts: 'either', defaultCountry: 'KG' }
	});
	const input = target.querySelector<HTMLInputElement>('input[name="identifier"]')!;

	async function type(text: string) {
		input.value = '';
		for (const character of text) {
			input.value += character;
			input.dispatchEvent(new Event('input', { bubbles: true }));
			flushSync();
			await tick();
		}
	}

	await type('555123456');
	expect(input.value).not.toBe('555123456');
	expect(input.value.replace(/\D/g, '')).toMatch(/555123456$/);

	await type('ada@example.com');
	expect(input.value).toBe('ada@example.com');

	void unmount(mounted);
	target.remove();
});
