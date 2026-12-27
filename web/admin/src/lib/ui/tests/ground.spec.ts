import { readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';

const css = readFileSync(new URL('../styles/ground.css', import.meta.url), 'utf8');

const names = (selector: string) => {
	const from = css.indexOf(selector);
	return [...css.slice(from, css.indexOf('}', from)).matchAll(/(--[\w-]+):/g)].map(
		([, name]) => name
	);
};

describe('the grounds', () => {
	it('fill the same things on a card and on the page', () => {
		const card = names("[data-ground='card'] {");

		expect(card).toContain('--fill-field');
		expect(names("[data-ground='page'] {")).toEqual(card);
	});
});
