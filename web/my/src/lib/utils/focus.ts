import type { Attachment } from 'svelte/attachments';

function isTextField(element: Element | null): boolean {
	if (element instanceof HTMLTextAreaElement) return true;
	if (!(element instanceof HTMLInputElement)) return false;
	return !['button', 'checkbox', 'radio', 'submit', 'reset', 'file', 'range', 'color'].includes(
		element.type
	);
}

export function focusOnShow(when: () => boolean = () => true): Attachment<HTMLElement> {
	return (node) => {
		if (!when()) return;
		const frame = requestAnimationFrame(() => {
			const active = document.activeElement;
			if (active !== node && isTextField(active)) return;
			node.focus({ preventScroll: true });
		});
		return () => cancelAnimationFrame(frame);
	};
}
