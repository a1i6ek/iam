// @vitest-environment jsdom
import { flushSync, mount, unmount } from 'svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import SideNav, { type SideNavGroup } from '../components/SideNav.svelte';

const groups = (closed = false): SideNavGroup[] => [
	{
		id: 'people',
		label: 'People',
		closed,
		items: [
			{
				href: '/users',
				label: 'Users',
				icon: 'ri-group-line',
				currentIcon: 'ri-group-fill',
				current: true
			},
			{ href: '/roles', label: 'Roles', icon: 'ri-shield-line' }
		]
	}
];

let mounted: object | undefined;

function show(props: Partial<{ closed: boolean; mini: boolean; ontoggle: (id: string) => void }>) {
	const { closed, ...rest } = props;
	mounted = mount(SideNav, {
		target: document.body,
		props: { label: 'Sections', groups: groups(closed), ...rest }
	});
	flushSync();
}

const link = (href: string) => document.querySelector(`a[href="${href}"]`)!;
/** jsdom has no inert of its own, so Svelte leaves it a plain property. */
const inert = (selector: string) => document.querySelector<HTMLElement>(selector)!.inert;

afterEach(async () => {
	if (mounted) await unmount(mounted);
	document.body.innerHTML = '';
});

describe('the side menu', () => {
	it('marks the page you are on, and no other', () => {
		show({});

		expect(link('/users').getAttribute('aria-current')).toBe('page');
		expect(link('/users').querySelector('.ri-group-fill')).not.toBeNull();
		expect(link('/roles').hasAttribute('aria-current')).toBe(false);
	});

	it('asks to fold the group whose name is pressed', () => {
		const ontoggle = vi.fn();
		show({ ontoggle });
		document.querySelector('button')!.click();

		expect(ontoggle).toHaveBeenCalledWith('people');
	});

	it('keeps a folded group from the keyboard, and says it holds the page', () => {
		show({ closed: true });

		expect(inert('.fold')).toBe(true);
		expect(document.querySelector('button')!.getAttribute('aria-expanded')).toBe('false');
		expect(document.querySelector('.dot')!.getAttribute('aria-label')).toContain('the page');
	});

	it('shows every icon when narrow, folded groups too, each one named', () => {
		show({ closed: true, mini: true });

		expect(inert('.fold')).toBe(false);
		expect(link('/roles').getAttribute('aria-label')).toBe('Roles');
		expect(inert('.heading')).toBe(true);
	});
});
