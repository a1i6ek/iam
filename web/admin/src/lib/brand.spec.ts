import { readdirSync, readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';
import { pageTitle } from './brand';

describe('the page title', () => {
	it.each([
		['the page, then the company', 'Users', 'Users · Avtotet'],
		['a page named as the company, once', ' Avtotet ', 'Avtotet'],
		['no name, the company alone', '  ', 'Avtotet']
	] as const)('%s', (_, name, want) => {
		expect(pageTitle(name)).toBe(want);
	});
});

describe('a panel page is titled as its heading', () => {
	const panel = new URL('../routes/(panel)/', import.meta.url);
	const pages = readdirSync(panel, { recursive: true, encoding: 'utf8' })
		.filter((file) => file.endsWith('+page.svelte'))
		.map((file) => {
			const text = readFileSync(new URL(file, panel), 'utf8');
			const heading = text.match(/<PageHeader\s+title="([^"]+)"/)?.[1];
			return { file, heading, title: text.match(/pageTitle\('([^']+)'\)/)?.[1] };
		})
		.filter(({ heading }) => heading);

	it('some have one', () => expect(pages.length).toBeGreaterThan(0));

	it.each(pages)('$file', ({ heading, title }) => expect(title).toBe(heading));
});
