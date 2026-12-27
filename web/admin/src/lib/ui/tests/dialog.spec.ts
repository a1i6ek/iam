// @vitest-environment jsdom
import { createRawSnippet, flushSync, mount, unmount } from 'svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import Dialog from '../components/Dialog.svelte';

const gutter = () => document.documentElement.style.scrollbarGutter;
const children = createRawSnippet(() => ({ render: () => '<p>Words</p>' }));
const shown = () => mount(Dialog, { target: document.body, props: { open: true, children } });

describe('a dialog', () => {
	beforeEach(() => {
		// jsdom draws no dialogs and has no scrollbar: a page 15 narrower than its window.
		HTMLDialogElement.prototype.showModal = function () {
			this.setAttribute('open', '');
		};
		HTMLDialogElement.prototype.close = function () {
			this.removeAttribute('open');
			this.dispatchEvent(new Event('close'));
		};
		vi.stubGlobal('matchMedia', () => ({ matches: true }));
		vi.spyOn(document.documentElement, 'clientWidth', 'get').mockReturnValue(innerWidth - 15);
	});

	afterEach(() => {
		vi.unstubAllGlobals();
		vi.restoreAllMocks();
		document.body.innerHTML = '';
	});

	it('keeps the room of the scrollbar it hides, and gives it back', () => {
		const dialog = shown();
		flushSync();
		expect(gutter()).toBe('stable');

		document.querySelector('dialog')?.dispatchEvent(new Event('cancel', { cancelable: true }));
		flushSync();
		expect(document.querySelector('dialog')?.open).toBe(false);
		expect(gutter()).toBeFalsy();
		void unmount(dialog);
	});

	it('gives it back when taken away while open, and only with the last one', async () => {
		const under = shown();
		const over = shown();
		flushSync();

		await unmount(over);
		expect(gutter()).toBe('stable');
		await unmount(under);
		expect(gutter()).toBeFalsy();
	});
});
