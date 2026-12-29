/** What opens a search, as aria-keyshortcuts writes it. */
export const SEARCH_KEYS = '/ Control+K Meta+K';

const TYPING = 'input, textarea, select, [contenteditable="true"], [role="combobox"]';

export function isCommandK(event: KeyboardEvent): boolean {
	return event.key.toLowerCase() === 'k' && (event.metaKey || event.ctrlKey);
}

/** Whether a key pressed on the page asks for its search. A "/" typed in a
 *  field, or at a list to find "Asia/Bishkek", is a character; and a dialog
 *  covers the page. */
export function opensSearch(event: KeyboardEvent): boolean {
	const slash = event.key === '/' && !event.metaKey && !event.ctrlKey && !event.altKey;
	if (event.defaultPrevented || !(slash || isCommandK(event))) return false;
	if (slash && (event.target as Element).closest?.(TYPING)) return false;

	return !document.querySelector('dialog[open]');
}
