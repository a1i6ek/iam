import { createRawSnippet } from 'svelte';
import { render } from 'svelte/server';
import { describe, expect, it, vi } from 'vitest';
import type { Column } from './table';
import DataTable from './DataTable.svelte';
import Time from './Time.svelte';

vi.mock('$app/state', () => ({ page: { data: { timeZone: 'Asia/Bishkek' } } }));

type Row = { id: string; name: string };

const nameCell = createRawSnippet((row: () => Row) => ({ render: () => `<b>${row().name}</b>` }));

/* What the server sends is what a reload shows first: it must already be the
   finished table, or the page redraws itself once the browser takes over. */
describe('a table rendered on the server', () => {
	const columns: Column<Row>[] = [
		{ key: 'name', label: 'Name', cell: nameCell },
		{ key: 'id', label: 'ID', hideBelow: '80rem', cell: nameCell },
		{ key: 'count', label: 'Count', align: 'end', cell: nameCell },
		{ key: 'actions', label: 'Actions', hideLabel: true, cell: nameCell }
	];

	const { body } = render(DataTable<Row>, {
		props: { columns, rows: [{ id: 'r1', name: 'Ada' }], empty: 'None.' }
	});
	const cells = [...body.matchAll(/<td role="cell"([^>]*)>/g)].map((match) => match[1]);

	it('draws a cell for every column, in a row', () => {
		expect(cells).toHaveLength(columns.length);
		expect(body).toContain('<b>Ada</b>');
	});

	it.each([
		['its label, for the narrow layout', 0, 'data-label="Name"'],
		['that it steps aside when narrow', 1, 'data-hide-below="80rem"'],
		['its alignment', 2, 'end'],
		['no label where the heading is hidden', 3, 'data-label=""']
	])('gives each cell %s', (_case, index, attribute) => {
		expect(cells[index]).toContain(attribute);
	});

	it('names every part by its table role', () => {
		for (const role of ['table', 'rowgroup', 'row', 'columnheader', 'cell']) {
			expect(body).toContain(`role="${role}"`);
		}
	});
});

describe('a time rendered on the server', () => {
	it.each([
		['the full time, in the zone the page was rendered for', false, '21 Dec 2026, 14:38'],
		['the full time on hover of a relative one', true, 'title="21 Dec 2026, 14:38"']
	])('writes %s', (_case, relative, expected) => {
		const { body } = render(Time, { props: { value: '2026-12-21T08:38:00Z', relative } });
		expect(body).toContain(expected);
	});
});
