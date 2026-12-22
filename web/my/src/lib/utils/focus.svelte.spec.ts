// @vitest-environment jsdom
import { flushSync, mount, unmount, type ComponentProps } from 'svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import TextField from '#lib/components/ui/TextField.svelte';

/** The next frame, where focusOnShow does its work. */
const frame = () => new Promise((done) => requestAnimationFrame(() => done(undefined)));

describe('a field’s autofocus (focusOnShow)', () => {
	const mounted: Record<string, unknown>[] = [];
	afterEach(() => {
		mounted.splice(0).forEach((component) => unmount(component));
		document.body.innerHTML = '';
	});

	function field(props: ComponentProps<typeof TextField>) {
		const target = document.createElement('div');
		document.body.append(target);
		mounted.push(mount(TextField, { target, props }));
		return target.querySelector('input') as HTMLInputElement;
	}

	it('puts the caret in the field once it is shown', async () => {
		const input = field({ label: 'Code', value: '', autofocus: true });
		await frame();
		expect(document.activeElement).toBe(input);
	});

	it('leaves a field without it alone', async () => {
		field({ label: 'Code', value: '' });
		await frame();
		expect(document.activeElement).toBe(document.body);
	});

	it('gives the caret back once a field disabled while sending is enabled again', async () => {
		const props = $state({ label: 'Code', value: '', autofocus: true, disabled: false });
		const input = field(props);
		await frame();

		// Sending: the field is disabled, and focus is on the button pressed.
		const button = document.createElement('button');
		document.body.append(button);
		props.disabled = true;
		flushSync();
		button.focus();
		expect(document.activeElement).toBe(button);

		props.disabled = false;
		flushSync();
		await frame();
		expect(document.activeElement).toBe(input);
	});

	it('never takes the caret from another field being typed in', async () => {
		const other = document.createElement('input');
		document.body.append(other);
		other.focus();
		field({ label: 'Code', value: '', autofocus: true });
		await frame();
		expect(document.activeElement).toBe(other);
	});

	it('never scrolls the page to the field', async () => {
		const focus = vi.spyOn(HTMLElement.prototype, 'focus');
		field({ label: 'Code', value: '', autofocus: true });
		await frame();
		expect(focus).toHaveBeenCalledWith({ preventScroll: true });
		focus.mockRestore();
	});
});
