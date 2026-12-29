// @vitest-environment jsdom
import { flushSync, mount, unmount } from 'svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import SearchButton from '../components/SearchButton.svelte';
import SearchDialog from '../components/SearchDialog.svelte';

const pages = [
	{ title: 'Users', where: 'People', icon: 'ri-group-line' as const },
	{ title: 'Roles', where: 'People', icon: 'ri-shield-line' as const },
	{ title: 'Logs', where: 'Overview', icon: 'ri-file-line' as const }
];

let mounted: Record<string, unknown> | undefined;

const press = (key: string, more: KeyboardEventInit = {}, target?: EventTarget) => {
	const event = new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true, ...more });
	(target ?? document.querySelector('input') ?? document.body).dispatchEvent(event);
	flushSync();
	return event;
};
const dialog = () => document.querySelector<HTMLDialogElement>('dialog.dialog')!;
const options = () => [...document.querySelectorAll<HTMLElement>('[role="option"]')];
const chosen = () => document.querySelector('[aria-selected="true"] .title')?.textContent;

function show(open = true) {
	const onselect = vi.fn();
	mounted = mount(SearchDialog, {
		target: document.body,
		props: {
			open,
			label: 'Search pages',
			placeholder: 'Search pages',
			empty: 'Nothing',
			search: (query: string) =>
				pages.filter((page) => page.title.toLowerCase().includes(query.trim().toLowerCase())),
			onselect
		}
	});
	flushSync();
	return onselect;
}

function type(words: string) {
	const input = document.querySelector('input')!;
	input.value = words;
	input.dispatchEvent(new Event('input', { bubbles: true }));
	flushSync();
}

describe('the search over the page', () => {
	beforeEach(() => {
		// jsdom draws no dialogs.
		HTMLDialogElement.prototype.showModal = function () {
			this.setAttribute('open', '');
		};
		HTMLDialogElement.prototype.close = function () {
			this.removeAttribute('open');
			this.dispatchEvent(new Event('close'));
		};
		vi.stubGlobal('matchMedia', () => ({ matches: true }));
	});

	afterEach(async () => {
		if (mounted) await unmount(mounted);
		mounted = undefined;
		document.body.innerHTML = '';
		vi.unstubAllGlobals();
	});

	it.each([
		['a slash', '/', {}],
		['Ctrl K', 'k', { ctrlKey: true }],
		['Command K', 'k', { metaKey: true }]
	])('opens on %s, with the caret in its field', (_case, key, more) => {
		show(false);
		expect(dialog().open).toBe(false);
		expect(press(key, more).defaultPrevented).toBe(true);

		expect(dialog().open).toBe(true);
		expect(document.activeElement).toBe(document.querySelector('input'));
	});

	it('leaves a slash typed in a field, and another open dialog, alone', () => {
		show(false);
		press('/', {}, document.body.appendChild(document.createElement('textarea')));
		expect(dialog().open).toBe(false);

		document.body.appendChild(document.createElement('dialog')).setAttribute('open', '');
		press('k', { ctrlKey: true }, document.body);
		expect(dialog().open).toBe(false);
	});

	it('closes on Command K, and types a slash', () => {
		show();
		expect(press('/').defaultPrevented).toBe(false);
		expect(dialog().open).toBe(true);
		press('k', { metaKey: true });
		expect(dialog().open).toBe(false);
	});

	it('shows everything under its headings, and what matches in one list', () => {
		show();
		expect([...document.querySelectorAll('.heading')].map((it) => it.textContent)).toEqual([
			'People',
			'Overview'
		]);

		type('ro');
		expect(document.querySelector('.heading')).toBeNull();
		expect(options()).toHaveLength(1);
		expect(document.querySelector('mark')?.textContent).toBe('Ro');
		expect(document.querySelector('.where')?.textContent).toBe('People');
	});

	it('moves with the arrows, around both ends, and opens with Enter', () => {
		const onselect = show();
		press('ArrowUp');
		expect(chosen()).toBe('Logs');
		press('ArrowDown');
		press('ArrowDown');
		expect(chosen()).toBe('Roles');
		expect(document.querySelector('input')!.getAttribute('aria-activedescendant')).toBe(
			options()[1].id
		);

		press('Enter');
		expect(onselect).toHaveBeenCalledExactlyOnceWith(pages[1]);
		expect(dialog().open).toBe(false);
	});

	it('leaves Enter to a word still being composed', () => {
		const onselect = show();
		press('Enter', { isComposing: true });
		expect(onselect).not.toHaveBeenCalled();
	});

	it('starts again from the first match as the words change', () => {
		show();
		press('ArrowDown');
		type('s');
		expect(chosen()).toBe('Users');
	});

	it('says when nothing matches, and Enter then does nothing', () => {
		const onselect = show();
		type('zebra');
		expect(document.querySelector('[role="status"]')?.textContent?.trim()).toBe('Nothing');
		press('ArrowDown');
		press('Enter');
		expect(onselect).not.toHaveBeenCalled();
		expect(dialog().open).toBe(true);
	});

	it('opens a page pressed, and opens empty the next time', () => {
		const onselect = show();
		type('lo');
		options()[0].click();
		flushSync();
		expect(onselect).toHaveBeenCalledWith(pages[2]);

		press('/', {}, document.body);
		expect(document.querySelector('input')!.value).toBe('');
		expect(options()).toHaveLength(3);
	});

	it.each([false, true])('has a button named the same folded or not (%s)', (mini) => {
		const onclick = vi.fn();
		mounted = mount(SearchButton, {
			target: document.body,
			props: { label: 'Search pages', mini, onclick }
		});
		flushSync();
		const button = document.querySelector('button')!;
		button.click();

		expect(button.getAttribute('aria-label')).toBe('Search pages');
		expect(button.getAttribute('aria-haspopup')).toBe('dialog');
		expect(onclick).toHaveBeenCalledOnce();
	});
});
