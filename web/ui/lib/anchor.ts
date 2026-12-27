import type { Attachment } from 'svelte/attachments';

export type Side = 'top' | 'bottom' | 'left' | 'right';

type Options = {
	side?: Side;
	align?: 'start' | 'center' | 'end';
	/** The space between the anchor and the popup, in pixels. */
	gap?: number;
	/** As wide as the anchor, and never narrower than this many pixels. */
	match?: number;
	/** Told the side it went to, each time it is placed. */
	onplace?: (side: Side) => void;
};

const EDGE = 8;

const opposite: Record<Side, Side> = { top: 'bottom', bottom: 'top', left: 'right', right: 'left' };

/**
 * Shows a popup in the browser's top layer, beside its anchor, so no card or
 * dialog can clip it: `<div {@attach anchored(() => trigger)}>`.
 * It turns to the other side where there is no room, stays inside the window,
 * and follows its anchor as the page scrolls. `data-side` says where it went.
 */
export function anchored(
	anchor: () => Element | null | undefined,
	{ side = 'bottom', align = 'start', gap = 4, match, onplace }: Options = {}
): Attachment<HTMLElement> {
	return (popup) => {
		// Not in jsdom, where the tests mount components.
		if (!popup.showPopover) return;

		popup.popover = 'manual';
		popup.showPopover();

		function place() {
			const box = anchor()?.getBoundingClientRect();
			if (!box) return;

			if (match !== undefined) popup.style.width = `${Math.max(box.width, match)}px`;

			const room: Record<Side, number> = {
				top: box.top - gap - EDGE,
				bottom: innerHeight - box.bottom - gap - EDGE,
				left: box.left - gap - EDGE,
				right: innerWidth - box.right - gap - EDGE
			};
			const upright = side === 'top' || side === 'bottom';

			popup.style.maxHeight = '';
			const wanted = upright ? popup.offsetHeight : popup.offsetWidth;
			const at = room[side] < wanted && room[opposite[side]] > room[side] ? opposite[side] : side;
			if (upright && wanted > room[at]) popup.style.maxHeight = `${Math.max(room[at], 96)}px`;

			const { offsetWidth: width, offsetHeight: height } = popup;
			const along = (start: number, size: number, own: number, limit: number) => {
				const from =
					align === 'start'
						? start
						: align === 'end'
							? start + size - own
							: start + (size - own) / 2;
				return Math.max(EDGE, Math.min(from, limit - own - EDGE));
			};

			const left = upright
				? along(box.left, box.width, width, innerWidth)
				: at === 'left'
					? box.left - gap - width
					: box.right + gap;
			const top = upright
				? at === 'top'
					? box.top - gap - height
					: box.bottom + gap
				: along(box.top, box.height, height, innerHeight);

			popup.style.left = `${left}px`;
			popup.style.top = `${top}px`;
			popup.dataset.side = at;
			onplace?.(at);
		}

		place();

		const sizes = new ResizeObserver(place);
		sizes.observe(popup);
		addEventListener('scroll', place, { capture: true, passive: true });
		addEventListener('resize', place);

		return () => {
			sizes.disconnect();
			removeEventListener('scroll', place, { capture: true });
			removeEventListener('resize', place);
			if (popup.matches(':popover-open')) popup.hidePopover();
		};
	};
}
