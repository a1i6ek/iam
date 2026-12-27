// @vitest-environment jsdom
import { createRawSnippet, flushSync, mount, unmount } from 'svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { Column } from '../lib/table';
import DataTable from '../components/DataTable.svelte';

type Row = { id: string; name: string };

// jsdom measures nothing; the table only listens for its own size.
vi.stubGlobal(
	'ResizeObserver',
	class {
		observe() {}
		disconnect() {}
	}
);

const rows: Row[] = ['a', 'b', 'c', 'd', 'e'].map((id) => ({ id, name: id.toUpperCase() }));

const nameCell = createRawSnippet((row: () => Row) => ({
	render: () => `<span><b>${row().name}</b> <button type="button">Copy</button></span>`
}));

const columns: Column<Row>[] = [{ key: 'name', label: 'Name', cell: nameCell }];

let mounted: Record<string, unknown> | undefined;

afterEach(() => {
	if (mounted) unmount(mounted);
	mounted = undefined;
	document.body.innerHTML = '';
});

function table(props: Record<string, unknown>) {
	mounted = mount(DataTable<Row>, {
		target: document.body,
		props: { columns, rows, empty: 'None.', ...props }
	});
	flushSync();
	return document.body;
}

function row(index: number): HTMLTableRowElement {
	return document.body.querySelectorAll<HTMLTableRowElement>('tbody tr')[index];
}

describe('opening a row', () => {
	it.each([
		['its text', (index: number) => row(index).querySelector('b'), true],
		['its open button', (index: number) => row(index).querySelector('.pin button'), true],
		[
			'a control in one of its cells',
			(index: number) => row(index).querySelector('td button'),
			false
		]
	])('a click on %s opens it: %s', (_case, target, opens) => {
		const onopen = vi.fn();
		table({ onopen, label: (item: Row) => `Open ${item.name}` });
		target(1)?.dispatchEvent(new MouseEvent('click', { bubbles: true, button: 0 }));
		expect(onopen).toHaveBeenCalledTimes(opens ? 1 : 0);
		if (opens) expect(onopen).toHaveBeenCalledWith(rows[1]);
	});

	it('opens nothing when the click ends a text selection', () => {
		const onopen = vi.fn();
		table({ onopen });
		const text = row(0).querySelector('b')!;
		const range = document.createRange();
		range.selectNodeContents(text);
		window.getSelection()?.addRange(range);
		text.dispatchEvent(new MouseEvent('click', { bubbles: true, button: 0 }));
		window.getSelection()?.removeAllRanges();
		expect(onopen).not.toHaveBeenCalled();
	});
});

describe('selecting rows', () => {
	function selecting(canSelect: (item: Row) => boolean = () => true, before: string[] = []) {
		let selected: string[] = before;
		const onselect = vi.fn((ids: string[]) => {
			selected = ids;
		});
		const onopen = vi.fn();
		table({
			get selected() {
				return selected;
			},
			onselect,
			onopen,
			canSelect
		});
		const click = (index: number, shiftKey = false) => {
			row(index)
				.querySelector<HTMLElement>('input[type="checkbox"]')!
				.dispatchEvent(new MouseEvent('click', { bubbles: true, shiftKey }));
			flushSync();
		};
		return { click, onselect, onopen, current: () => selected };
	}

	it('ticks one row without opening it', () => {
		const { click, onopen, current } = selecting();
		click(2);
		expect(current()).toEqual(['c']);
		expect(onopen).not.toHaveBeenCalled();
	});

	it('ticks every row between with shift held, in the rows’ order', () => {
		const { click, current } = selecting();
		click(3);
		click(1, true);
		expect(current()).toEqual(['b', 'c', 'd']);
	});

	it('leaves out what cannot be selected in a shift range', () => {
		const { click, current } = selecting((item) => item.id !== 'c');
		click(0);
		click(4, true);
		expect(current()).toEqual(['a', 'b', 'd', 'e']);
	});

	it('keeps what was ticked on another page', () => {
		const { click, current } = selecting(undefined, ['elsewhere']);
		click(0);
		expect(current()).toEqual(['elsewhere', 'a']);
	});

	it('names the header box without drawing its label as a column heading', () => {
		selecting();
		const header = document.body.querySelector('th.tick')!;
		expect(header.querySelector('input[type="checkbox"]')?.getAttribute('aria-label')).toBe(
			'Select every row'
		);
		expect(header.querySelector('.tick-label')?.getAttribute('aria-hidden')).toBe('true');
	});
});
