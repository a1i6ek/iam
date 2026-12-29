import { getContext, setContext } from 'svelte';

/** The few words the components say by themselves. */
export type Labels = {
	close: string;
	clear: string;
	copy: string;
	copied: string;
	dismiss: string;
	notifications: string;
	showPassword: string;
	hidePassword: string;
	previousMonth: string;
	nextMonth: string;
	month: string;
	year: string;
	choose: string;
	nothingToChoose: string;
	openSearch: string;
	closeSearch: string;
	/** What the arrows and Enter do in a list, beside those keys. */
	move: string;
	open: string;
	toLight: string;
	toDark: string;
	/** Of a folded group in a menu. */
	holdsCurrent: string;
};

const ENGLISH: Labels = {
	close: 'Close',
	clear: 'Clear',
	copy: 'Copy',
	copied: 'Copied',
	dismiss: 'Dismiss',
	notifications: 'Notifications',
	showPassword: 'Show password',
	hidePassword: 'Hide password',
	previousMonth: 'Previous month',
	nextMonth: 'Next month',
	month: 'Month',
	year: 'Year',
	choose: 'Choose…',
	nothingToChoose: 'Nothing to choose from',
	openSearch: 'Open the search',
	closeSearch: 'Close the search',
	move: 'Move',
	open: 'Open',
	toLight: 'Switch to the light theme',
	toDark: 'Switch to the dark theme',
	holdsCurrent: 'holds the page you are on'
};

const KEY = Symbol('ui-labels');

/** Said once, in a translated app's root layout; what it leaves out stays English. */
export function provideLabels(labels: () => Partial<Labels>): void {
	setContext(KEY, labels);
}

export function useLabels(): Labels {
	const given = getContext<(() => Partial<Labels>) | undefined>(KEY);

	return new Proxy(ENGLISH, {
		get: (english, name: keyof Labels) => given?.()[name] ?? english[name]
	});
}
