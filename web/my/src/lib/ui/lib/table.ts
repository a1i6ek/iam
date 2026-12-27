import type { Snippet } from 'svelte';

export type Column<Row = never> = {
	key: string;
	label?: string;
	min?: string;
	align?: 'start' | 'end';
	grow?: boolean;
	hideLabel?: boolean;
	/** Steps aside where the table is narrower than this, so what matters most
	    keeps its room; the row's details still hold it. */
	hideBelow?: '64rem' | '80rem';
	/** What the column shows of a row. The table draws the cell around it, so
	    a cell always matches its heading, rendered on the server as well. */
	cell: Snippet<[Row]>;
};
