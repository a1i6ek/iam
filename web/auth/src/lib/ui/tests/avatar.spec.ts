// @vitest-environment jsdom
import { flushSync, mount, unmount } from 'svelte';
import { afterEach, describe, expect, it } from 'vitest';
import Avatar from '../components/Avatar.svelte';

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
	it("shows the person's picture where they have one", () => {
		const shown = avatar('/ada.jpg');
		expect(shown.querySelector('img')?.getAttribute('src')).toBe('/ada.jpg');
		expect(shown.querySelector('svg')).toBeNull();
	});

	it.each([
		['with no picture', undefined],
		['with an empty one', '']
	])('shows the default person, and no initials, %s', (_, picture) => {
		const shown = avatar(picture);
		expect(shown.querySelector('svg')).not.toBeNull();
		expect(shown.textContent?.trim()).toBe('');
	});

	it('shows the default person when the picture cannot load', () => {
		const shown = avatar('/ada.jpg');
		shown.querySelector('img')?.dispatchEvent(new Event('error'));
		flushSync();
		expect(shown.querySelector('img')).toBeNull();
		expect(shown.querySelector('svg')).not.toBeNull();
	});
});
