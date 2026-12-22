import type { Attachment } from 'svelte/attachments';

/** A field someone types in, as opposed to a button or a box to tick. */
function isTextField(element: Element | null): boolean {
	if (element instanceof HTMLTextAreaElement) return true;
	if (!(element instanceof HTMLInputElement)) return false;
	return !['button', 'checkbox', 'radio', 'submit', 'reset', 'file', 'range', 'color'].includes(
		element.type
	);
}

/**
 * Puts the caret in a step's field once it is on the page, and again each
 * time `when` turns true: a field disabled while its form was sent loses
 * focus, and gets it back with the answer. `when` is read inside, so the
 * attachment runs again whenever what it reads changes.
 *
 * It never scrolls, and never takes the caret from another field the person
 * is typing in.
 */
export function focusOnShow(when: () => boolean = () => true): Attachment<HTMLElement> {
	return (node) => {
		if (!when()) return;
		// After this update is on the screen: a field just enabled takes focus.
		const frame = requestAnimationFrame(() => {
			const active = document.activeElement;
			if (active !== node && isTextField(active)) return;
			node.focus({ preventScroll: true });
		});
		return () => cancelAnimationFrame(frame);
	};
}
