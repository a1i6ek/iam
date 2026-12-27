import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';
import CellCount from '../components/CellCount.svelte';
import CellEmpty from '../components/CellEmpty.svelte';
import CellTags from '../components/CellTags.svelte';

const words = (body: string) =>
	body
		.replace(/<!--.*?-->|<[^>]+>/g, ' ')
		.replace(/\s+/g, ' ')
		.trim();

describe('a table cell', () => {
	it.each([
		[[], 'None'],
		[['a'], 'a'],
		[['a', 'b'], 'a b'],
		[['a', 'b', 'c', 'd'], 'a b +2']
	])('shows two of %j and counts the rest', (tags, shown) => {
		expect(words(render(CellTags, { props: { tags } }).body)).toMatch(
			new RegExp(`^${shown.replace('+', '\\+')}( c, d)?$`)
		);
	});

	it('leads to what it counts, and nowhere when there is none', () => {
		expect(render(CellCount, { props: { count: 1200, href: '/users' } }).body).toContain(
			'<a href="/users"'
		);
		expect(words(render(CellCount, { props: { count: 1200 } }).body)).toBe('1,200');
		expect(render(CellCount, { props: { count: 0, href: '/users' } }).body).not.toContain('<a');
	});

	it('says nothing in a word', () => {
		expect(words(render(CellEmpty, { props: { label: 'Never' } }).body)).toBe('Never');
		expect(words(render(CellEmpty).body)).toBe('None');
	});
});
