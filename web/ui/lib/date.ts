/* Days as the API names them, "2026-12-27", with no time and no zone. */

const DAY_MS = 86_400_000;

const pad = (n: number, width = 2) => String(n).padStart(width, '0');

const iso = (year: number, month: number, day: number) =>
	`${pad(year, 4)}-${pad(month)}-${pad(day)}`;

const utc = (day: string) => new Date(`${day}T00:00:00Z`);

const isoOf = (date: Date) => iso(date.getUTCFullYear(), date.getUTCMonth() + 1, date.getUTCDate());

export function isDay(value: string | undefined): value is string {
	if (!value || !/^\d{4}-\d{2}-\d{2}$/.test(value)) return false;
	const date = utc(value);
	return !Number.isNaN(date.getTime()) && isoOf(date) === value;
}

export function todayIso(): string {
	const now = new Date();
	return iso(now.getFullYear(), now.getMonth() + 1, now.getDate());
}

/** "27/12/2026", as a day is shown and typed. */
export function formatDay(day: string): string {
	return day.split('-').reverse().join('/');
}

/** What was typed, as a day: 27/12/2026, 27.12.2026 or 2026-12-27. */
export function parseDay(text: string): string | undefined {
	const typed = text.trim();
	if (isDay(typed)) return typed;

	const parts = /^(\d{1,2})[/.-](\d{1,2})[/.-](\d{4})$/.exec(typed);
	if (!parts) return undefined;

	const day = iso(Number(parts[3]), Number(parts[2]), Number(parts[1]));
	return isDay(day) ? day : undefined;
}

export function addDays(day: string, count: number): string {
	return isoOf(new Date(utc(day).getTime() + count * DAY_MS));
}

/** The same day of another month, or that month's last: 31 January, then 28 February. */
export function addMonths(day: string, count: number): string {
	const [year, month, date] = day.split('-').map(Number);
	const first = new Date(Date.UTC(year, month - 1 + count, 1));
	const last = new Date(Date.UTC(first.getUTCFullYear(), first.getUTCMonth() + 1, 0)).getUTCDate();
	return iso(first.getUTCFullYear(), first.getUTCMonth() + 1, Math.min(date, last));
}

/** Six weeks from Monday that hold the day's month, so the calendar keeps its height. */
export function weeksOf(day: string): string[][] {
	const first = `${day.slice(0, 7)}-01`;
	const monday = addDays(first, -((utc(first).getUTCDay() + 6) % 7));
	return Array.from({ length: 6 }, (_, week) =>
		Array.from({ length: 7 }, (_, weekday) => addDays(monday, week * 7 + weekday))
	);
}

export function within(day: string, min?: string, max?: string): boolean {
	return (!min || day >= min) && (!max || day <= max);
}
