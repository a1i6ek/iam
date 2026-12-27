import { createRawSnippet } from 'svelte';
import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';
import type { Column } from '../lib/table';
import DataTable from '../components/DataTable.svelte';

type Row = { id: string; name: string };

const nameCell = createRawSnippet((row: () => Row) => ({ render: () => `<b>${row().name}</b>` }));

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
		['the first as the heading of a narrow row', 0, 'lead'],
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
