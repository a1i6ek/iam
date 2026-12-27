// @vitest-environment jsdom
import { flushSync, mount, unmount } from 'svelte';
import { afterEach, expect, it } from 'vitest';
import DatePicker from '../components/DatePicker.svelte';

let cleanup = () => {};
afterEach(() => cleanup());

it('closes its calendar when the focus goes elsewhere, not when it moves inside', () => {
	const other = document.createElement('input');
	document.body.append(other);
	const component = mount(DatePicker, {
		target: document.body,
		props: { label: 'Day', value: '2026-12-27' }
	});
	cleanup = () => {
		unmount(component);
		other.remove();
	};
	flushSync();

	document.querySelector<HTMLElement>('[aria-haspopup="dialog"]')!.click();
	flushSync();
	const days = document.querySelectorAll<HTMLElement>('[role="dialog"] td button');
	days[0].focus();
	days[1].focus();
	flushSync();
	expect(document.querySelector('[role="dialog"]')).not.toBeNull();

	other.focus();
	flushSync();
	expect(document.querySelector('[role="dialog"]')).toBeNull();
});
