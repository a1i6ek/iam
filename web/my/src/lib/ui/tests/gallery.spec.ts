import { readFileSync } from 'node:fs';
import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';
import Gallery from '../Gallery.svelte';

const read = (file: string) => readFileSync(new URL(`../${file}`, import.meta.url), 'utf8');

// What others are made of: seen in those, or drawn by the page around them.
const parts = [
	'AppBar',
	'Breadcrumbs',
	'Dialog',
	'FieldBox',
	'FieldRow',
	'Form',
	'PageContainer',
	'TabList',
	'Toaster'
];

describe('the design system', () => {
	it('shows every component it exports', () => {
		const names = [...read('index.ts').matchAll(/default as (\w+)/g)].map(([, name]) => name);
		const gallery = read('Gallery.svelte');

		expect(names.length).toBeGreaterThan(50);
		expect(names.filter((name) => !parts.includes(name) && !gallery.includes(`<${name}`))).toEqual(
			[]
		);
	});

	it('draws every component on the server', () => {
		const { body } = render(Gallery);

		for (const title of ['Buttons', 'Fields', 'Choices', 'Dialogs', 'Messages', 'Lists']) {
			expect(body).toContain(title);
		}
	});
});
