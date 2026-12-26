export const LIST_PAGE_SIZE = 50;

type OffsetPage = { total: number; offset: number };

export function nextOffset(page: OffsetPage, count: number): number | undefined {
	const next = page.offset + count;

	return count > 0 && next < page.total ? next : undefined;
}

export function uniqueById<Row extends { id: string }>(rows: Row[]): Row[] {
	const seen = new Set<string>();

	return rows.filter((row) => !seen.has(row.id) && (seen.add(row.id), true));
}

// eslint-disable-next-line @typescript-eslint/no-unused-vars
export function firstPage(...filter: unknown[]): number {
	return LIST_PAGE_SIZE;
}
