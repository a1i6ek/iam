// @vitest-environment jsdom
import { flushSync, mount, unmount } from 'svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import HeaderSearch from '../components/HeaderSearch.svelte';

const pages = ['Users', 'Roles', 'Logs'].map((title) => ({
	title,
	where: 'Pages',
	icon: 'ri-file-line' as const
}));

let mounted: Record<string, unknown> | undefined;

afterEach(() => {
	if (mounted) unmount(mounted);
	mounted = undefined;
	document.body.innerHTML = '';
});

function search(suggests = false) {
	const onselect = vi.fn();
	mounted = mount(HeaderSearch, {
		target: document.body,
		props: {
			label: 'Search',
			placeholder: 'Search',
			empty: 'Nothing',
			search: (query: string) =>
				pages.filter((page) => page.title.toLowerCase().includes(query.toLowerCase())),
			suggests,
			onselect
		}
	});
	flushSync();
	const input = document.querySelector<HTMLInputElement>('input')!;
	const press = (key: string, more: KeyboardEventInit = {}, target: EventTarget = input) => {
		target.dispatchEvent(
			new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true, ...more })
		);
		flushSync();
	};
	const options = () => [...document.querySelectorAll('ul:not([hidden]) [role="option"]')];
	return { input, press, options, onselect };
}

describe('the search in the header', () => {
	it.each([
		['a slash', '/', {}],
		['Ctrl K', 'k', { ctrlKey: true }],
		['Command K', 'k', { metaKey: true }]
	])('takes the focus on %s', async (_case, key, more) => {
		const { input, press } = search();
		press(key, more, document.body);
		await vi.waitFor(() => expect(document.activeElement).toBe(input));
	});

	it('leaves a slash typed in another field, and an open dialog, alone', async () => {
		const { input, press } = search();
		press('/', {}, document.body.appendChild(document.createElement('textarea')));
		const list = document.body.appendChild(document.createElement('button'));
		list.setAttribute('role', 'combobox');
		press('/', {}, list);
		document.body.appendChild(document.createElement('dialog')).setAttribute('open', '');
		press('k', { ctrlKey: true }, document.body);
		await new Promise((settled) => setTimeout(settled, 10));
		expect(document.activeElement).not.toBe(input);
	});

	it('shows suggestions before anything is typed only where asked to', () => {
		const plain = search();
		plain.input.focus();
		flushSync();
		expect(plain.options()).toHaveLength(0);
		unmount(mounted!);
		mounted = undefined;

		const suggesting = search(true);
		suggesting.input.focus();
		flushSync();
		expect(suggesting.options()).toHaveLength(3);
	});

	it('moves through what matches with the arrows and opens it with Enter', () => {
		const { input, press, onselect } = search(true);
		input.focus();
		flushSync();
		press('ArrowDown');
		press('Enter');
		expect(onselect).toHaveBeenCalledWith(pages[1]);
	});
});
