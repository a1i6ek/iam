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

function avatar(picture?: string): HTMLElement {
	const user = { first_name: 'Ada', last_name: 'Lovelace', email: 'ada@x.test', avatar: picture };
	mounted = mount(Avatar, { target: document.body, props: { user } });
	flushSync();
	return document.body;
}

describe('an avatar', () => {
	it("shows the person's picture where they have one", () => {
		const shown = avatar('v1');
		expect(shown.querySelector('img')?.getAttribute('src')).toBe('/api/v1/my/avatar?v=v1');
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
		const shown = avatar('v1');
		shown.querySelector('img')?.dispatchEvent(new Event('error'));
		flushSync();
		expect(shown.querySelector('img')).toBeNull();
		expect(shown.querySelector('svg')).not.toBeNull();
	});
});
