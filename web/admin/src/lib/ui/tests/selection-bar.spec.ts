// @vitest-environment jsdom
import { createRawSnippet, flushSync, mount, unmount } from 'svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import SelectionBar from '../components/SelectionBar.svelte';

let mounted: Record<string, unknown> | undefined;

afterEach(() => {
	if (mounted) unmount(mounted);
	mounted = undefined;
	document.body.innerHTML = '';
});

const actions = createRawSnippet(() => ({ render: () => '<button type="button">Delete</button>' }));

function bar(count: number, noun?: string) {
	const onreset = vi.fn();
	mounted = mount(SelectionBar, {
		target: document.body,
		props: { count, noun, onreset, children: actions }
	});
	flushSync();
	return { onreset, status: () => document.querySelector('[role="status"]')?.textContent };
}

const escape = (target: EventTarget = document.body) =>
	target.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));

describe('the selection bar', () => {
	it('is not shown while nothing is selected', () => {
		bar(0, 'user');
		expect(document.querySelector('[role="region"]')).toBeNull();
	});

	it.each([
		[1, 'user', '1 user selected'],
		[3, 'user', '3 users selected'],
		[2, undefined, '2 records selected']
	])('counts %i %s as "%s"', (count, noun, sentence) => {
		expect(bar(count, noun).status()?.replace(/\s+/g, ' ').trim()).toBe(sentence);
	});

	it('clears the selection from its close button', () => {
		const { onreset } = bar(2, 'user');
		document.querySelector<HTMLButtonElement>('[aria-label="Clear selection (Esc)"]')!.click();
		expect(onreset).toHaveBeenCalledOnce();
	});

	it('clears the selection on Escape', () => {
		const { onreset } = bar(2, 'user');
		escape();
		expect(onreset).toHaveBeenCalledOnce();
	});

	it('clears the selection on Escape from the checkbox just ticked', () => {
		const { onreset } = bar(2, 'user');
		const checkbox = document.body.appendChild(document.createElement('input'));
		checkbox.type = 'checkbox';
		escape(checkbox);
		expect(onreset).toHaveBeenCalledOnce();
	});

	it('leaves Escape to a field being typed in, or a dialog that is open', () => {
		const { onreset } = bar(2, 'user');
		const input = document.body.appendChild(document.createElement('input'));
		escape(input);
		const dialog = document.body.appendChild(document.createElement('dialog'));
		dialog.setAttribute('open', '');
		escape();
		expect(onreset).not.toHaveBeenCalled();
	});
});
