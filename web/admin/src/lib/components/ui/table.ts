import type { Snippet } from 'svelte';

/** A column of a DataTable: its heading, and the snippet that draws its cell in a row. */
export type Column<Row = never> = {
	key: string;
	label?: string;
	min?: string;
	align?: 'start' | 'end';
	/** Takes the width the other columns leave, rather than sharing it out. */
	grow?: boolean;
	/** Said to a screen reader only: a column of buttons needs no visible heading. */
	hideLabel?: boolean;
	/** Steps aside where the table is narrower than this, so what matters most
	    keeps its room; the row's details still hold it. */
	hideBelow?: '64rem' | '80rem';
	/** What the column shows of a row. The table draws the cell around it, so
	    a cell always matches its heading, rendered on the server as well. */
	cell: Snippet<[Row]>;
};

/** How many of a list a cell shows before it says how many more there are. */
export const SHOWN_IN_A_CELL = 2;

/** The first few of a list for a cell, and the rest, which it only counts. */
export function firstFew<Item>(items: Item[]): { shown: Item[]; more: Item[] } {
	return { shown: items.slice(0, SHOWN_IN_A_CELL), more: items.slice(SHOWN_IN_A_CELL) };
}

/** Enough of a UUID to tell rows apart at a glance; the whole one is copied. */
export function shortId(id: string): string {
	return id.replace(/-/g, '').slice(0, 8);
}
