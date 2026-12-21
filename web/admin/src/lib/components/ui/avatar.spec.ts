// @vitest-environment jsdom
import { flushSync, mount, unmount } from 'svelte';
import { afterEach, describe, expect, it } from 'vitest';
import Avatar from './Avatar.svelte';

let mounted: Record<string, unknown> | undefined;

afterEach(() => {
	if (mounted) unmount(mounted);
	mounted = undefined;
	document.body.innerHTML = '';
});

function avatar(src?: string): HTMLElement {
	mounted = mount(Avatar, { target: document.body, props: { src } });
	flushSync();
	return document.body;
}

describe('an avatar', () => {
	it('shows the picture where there is one', () => {
		const shown = avatar('https://cdn.test/ada.png');
		expect(shown.querySelector('img')?.getAttribute('src')).toBe('https://cdn.test/ada.png');
		expect(shown.querySelector('svg')).toBeNull();
	});

	it.each([
		['with no picture', undefined],
		['with an empty one', '']
	])('shows the default person, and no letters, %s', (_, src) => {
		const shown = avatar(src);
		expect(shown.querySelector('svg')).not.toBeNull();
		expect(shown.textContent?.trim()).toBe('');
	});

	it('shows the default person when the picture cannot load', () => {
		const shown = avatar('https://cdn.test/gone.png');
		shown.querySelector('img')?.dispatchEvent(new Event('error'));
		flushSync();
		expect(shown.querySelector('img')).toBeNull();
		expect(shown.querySelector('svg')).not.toBeNull();
	});
});
