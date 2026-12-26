import { parseDate, type DateValue } from '@ark-ui/svelte/date-picker';

const pad = (n: number, width = 2) => String(n).padStart(width, '0');

export function toDate(iso: string | undefined): DateValue | undefined {
	if (!iso || !/^\d{4}-\d{2}-\d{2}$/.test(iso)) return undefined;

	try {
		return parseDate(iso);
	} catch {
		return undefined;
	}
}

export const timeZone =
	typeof Intl !== 'undefined' ? Intl.DateTimeFormat().resolvedOptions().timeZone : 'UTC';

export function todayIso(): string {
	const now = new Date();
	return `${pad(now.getFullYear(), 4)}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}`;
}

export function toIso(date: DateValue): string {
	return `${pad(date.year, 4)}-${pad(date.month)}-${pad(date.day)}`;
}

export function formatDay(date: DateValue): string {
	return `${pad(date.day)}/${pad(date.month)}/${pad(date.year, 4)}`;
}

export function parseDay(text: string): DateValue | undefined {
	const trimmed = text.trim();

	const iso = toDate(trimmed);
	if (iso) return iso;

	const match = /^(\d{1,2})[/.-](\d{1,2})[/.-](\d{4})$/.exec(trimmed);
	if (!match) return undefined;

	return toDate(`${match[3]}-${pad(Number(match[2]))}-${pad(Number(match[1]))}`);
}
