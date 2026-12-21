/* Dates are formatted in one fixed English form and in the reader's time
   zone when it is known (Time, from the page's data), so the server and
   the browser write the same text and a reloaded page never redraws it. */
const LOCALE = 'en-GB';

const dateTimeFormats = new Map<string, Intl.DateTimeFormat>();

function formatter(options: Intl.DateTimeFormatOptions, timeZone?: string): Intl.DateTimeFormat {
	const key = JSON.stringify([options, timeZone ?? '']);
	let format = dateTimeFormats.get(key);
	if (!format) {
		format = new Intl.DateTimeFormat(LOCALE, { ...options, timeZone });
		dateTimeFormats.set(key, format);
	}
	return format;
}

/** Whether a time zone is one this runtime knows, so it can be trusted from a cookie. */
export function isTimeZone(value: string | undefined): value is string {
	if (!value) return false;
	try {
		new Intl.DateTimeFormat(LOCALE, { timeZone: value });
		return true;
	} catch {
		return false;
	}
}

/** 21 Dec 2026, 14:38 */
export function formatDateTime(value: string, timeZone?: string): string {
	const date = new Date(value);

	return Number.isNaN(date.getTime())
		? value
		: formatter(
				{ day: 'numeric', month: 'short', year: 'numeric', hour: '2-digit', minute: '2-digit' },
				timeZone
			).format(date);
}

/** 21 Dec 2026 */
export function formatDate(value: string, timeZone?: string): string {
	const date = new Date(value);

	return Number.isNaN(date.getTime())
		? value
		: formatter({ day: 'numeric', month: 'short', year: 'numeric' }, timeZone).format(date);
}

const MINUTE = 60_000;
const HOUR = 60 * MINUTE;
const DAY = 24 * HOUR;

export function formatRelative(value: string, now: Date = new Date(), timeZone?: string): string {
	const date = new Date(value);
	if (Number.isNaN(date.getTime())) return value;

	const elapsed = now.getTime() - date.getTime();

	if (elapsed < MINUTE) return 'just now';
	if (elapsed < HOUR) return `${Math.floor(elapsed / MINUTE)} min ago`;

	const days = calendarDaysBetween(date, now, timeZone);
	if (elapsed < DAY && days === 0) return `${Math.floor(elapsed / HOUR)} h ago`;
	if (days === 1) return 'yesterday';
	if (days < 7) return `${days} days ago`;

	return formatter({ day: 'numeric', month: 'short' }, timeZone).format(date);
}

export function formatDayHeading(value: string, now: Date = new Date(), timeZone?: string): string {
	const date = new Date(value);
	if (Number.isNaN(date.getTime())) return value;

	const days = calendarDaysBetween(date, now, timeZone);
	if (days === 0) return 'Today';
	if (days === 1) return 'Yesterday';

	return formatter({ weekday: 'long', day: 'numeric', month: 'short' }, timeZone).format(date);
}

export function formatTime(value: string, timeZone?: string): string {
	const date = new Date(value);

	return Number.isNaN(date.getTime())
		? value
		: formatter({ hour: '2-digit', minute: '2-digit' }, timeZone).format(date);
}

export function formatShortDay(day: string): string {
	const [year, month, date] = day.split('-').map(Number);
	const parsed = new Date(year, month - 1, date);

	return Number.isNaN(parsed.getTime())
		? day
		: formatter({ day: 'numeric', month: 'short' }).format(parsed);
}

export function describeUserAgent(agent: string): string {
	if (!agent) return 'Unknown device';

	const browser =
		[
			['Edge', /Edg\//],
			['Opera', /OPR\//],
			['Firefox', /Firefox\//],
			['Chrome', /Chrome\//],
			['Safari', /Version\/.*Safari\//],
			['curl', /^curl\//]
		].find(([, pattern]) => (pattern as RegExp).test(agent))?.[0] ?? 'Browser';

	const system =
		[
			['iOS', /iPhone|iPad/],
			['Android', /Android/],
			['macOS', /Mac OS X|Macintosh/],
			['Windows', /Windows/],
			['Linux', /Linux/]
		].find(([, pattern]) => (pattern as RegExp).test(agent))?.[0] ?? '';

	return system ? `${browser} on ${system}` : String(browser);
}

/** The calendar days from one moment to another, as a wall calendar in the zone counts them. */
function calendarDaysBetween(from: Date, to: Date, timeZone?: string): number {
	return dayNumber(to, timeZone) - dayNumber(from, timeZone);
}

function dayNumber(date: Date, timeZone?: string): number {
	const parts = formatter({ year: 'numeric', month: 'numeric', day: 'numeric' }, timeZone)
		.formatToParts(date)
		.reduce<Record<string, number>>(
			(all, part) => ({ ...all, [part.type]: Number(part.value) }),
			{}
		);

	return Math.round(Date.UTC(parts.year, parts.month - 1, parts.day) / DAY);
}

export function initials(name: string): string {
	const words = name.split(/\s+/).filter(Boolean);
	const letters = words.length > 1 ? words[0][0] + words[1][0] : (words[0] ?? '').slice(0, 2);

	return letters.toUpperCase();
}

/** What an account is known by: its address, else its number, else, for
 *  one that signs in only through a social provider, its @username. */
export function identifierOf(user: { email: string; phone: string; username: string }): string {
	return user.email || user.phone || `@${user.username}`;
}

/** What an administrator types to confirm deleting what is chosen: its name
 *  when there is one, how many there are when there are several. */
export function typedConfirmation(names: string[], noun: string, verb = 'delete'): string {
	return names.length === 1 ? names[0] : `${verb} ${countOf(names.length, noun)}`;
}

export function countOf(n: number, noun: string): string {
	return `${n.toLocaleString('en')} ${noun}${n === 1 ? '' : 's'}`;
}
