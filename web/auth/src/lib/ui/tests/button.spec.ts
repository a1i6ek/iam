import { createRawSnippet } from 'svelte';
import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';
import Button from '../components/Button.svelte';
import IconButton from '../components/IconButton.svelte';

const words = createRawSnippet(() => ({ render: () => '<b>Save</b>' }));
const button = (props: object) => render(Button, { props: { children: words, ...props } }).body;
const iconButton = (props: object = {}) =>
	render(IconButton, { props: { icon: 'ri-add-line', label: 'Add', ...props } }).body;

describe('a button', () => {
	it.each([
		['is not a submit unless asked', {}, 'type="button"'],
		['submits when asked', { type: 'submit' }, 'type="submit"'],
		['is a size up as wide as its form', { block: true }, 'data-size="lg"'],
		['says it is busy', { loading: true }, 'aria-busy="true"'],
		['takes no second press while busy', { loading: true }, 'disabled'],
		['keeps its words while busy, for its name and its width', { loading: true }, 'Save'],
		['says it is pressed', { pressed: true }, 'aria-pressed="true"'],
		['says it is not', { pressed: false }, 'aria-pressed="false"'],
		['keeps a class it is given', { class: 'wide' }, 'control wide']
	])('%s', (_case, props, expected) => {
		expect(button(props)).toContain(expected);
	});

	it('with an address is a link, which leads nowhere once disabled', () => {
		expect(button({ href: '/next' })).toMatch(/<a [^>]*href="\/next"/);

		const disabled = button({ href: '/next', disabled: true });
		expect(disabled).toContain('aria-disabled="true"');
		expect(disabled).not.toContain('href=');
	});
});

describe('an icon button', () => {
	it('is named by its label', () => {
		expect(iconButton()).toContain('aria-label="Add"');
	});

	it.each(['sm', 'md', 'lg'])('is the button of the same size, %s', (size) => {
		for (const body of [iconButton({ size, variant: 'soft' }), button({ size, variant: 'soft' })]) {
			expect(body).toContain('class="control"');
			expect(body).toContain(`data-size="${size}"`);
			expect(body).toContain('data-variant="soft"');
		}
	});

	it('is a link too, and says what it opens', () => {
		expect(iconButton({ href: '/next' })).toMatch(/<a [^>]*href="\/next"/);
		expect(iconButton({ expanded: false, controls: 'menu' })).toContain('aria-expanded="false"');
	});
});
