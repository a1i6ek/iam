// @vitest-environment jsdom
import { flushSync, mount, unmount } from 'svelte';
import { afterEach, describe, expect, it } from 'vitest';
import Avatar, { initials } from './Avatar.svelte';

let mounted: Record<string, unknown> | undefined;

afterEach(() => {
	if (mounted) unmount(mounted);
	mounted = undefined;
	document.body.innerHTML = '';
});

function avatar(props: { src?: string; name?: string }): HTMLElement {
	mounted = mount(Avatar, { target: document.body, props });
	flushSync();
	return document.body;
}

describe('an avatar', () => {
	// shadcn's avatar (bits-ui) loads the picture first and shows the fallback
	// until it has: a picture that never loads, or fails, leaves the fallback.
	it('puts the picture in, the fallback shown until it loads', () => {
		const shown = avatar({ src: 'https://cdn.test/ada.png', name: 'Ada Lovelace' });
		const image = shown.querySelector('img');
		expect(image?.getAttribute('src')).toBe('https://cdn.test/ada.png');
		expect(image?.style.display).toBe('none');
		expect(shown.textContent?.trim()).toBe('AL');
	});

	it.each([
		['with no picture', undefined],
		['with an empty one', '']
	])('shows the default person when it has no name, %s', (_, src) => {
		const shown = avatar({ src });
		expect(shown.querySelector('.ri-user-3-fill')).not.toBeNull();
		expect(shown.textContent?.trim()).toBe('');
	});

	it('names the person with letters, never the picture', () => {
		const shown = avatar({ name: 'Ada Lovelace' });
		expect(shown.querySelector('img')).toBeNull();
		expect(shown.querySelector('.ri-user-3-fill')).toBeNull();
	});
});

describe('initials', () => {
	it.each([
		['Ada Lovelace', 'AL'],
		['ada byron lovelace', 'AL'],
		['Ада', 'А'],
		['ada.lovelace@example.com', 'AL'],
		['admin@example.com', 'A'],
		['   ', ''],
		[undefined, '']
	])('reads %s as %s', (name, expected) => {
		expect(initials(name)).toBe(expected);
	});
});
