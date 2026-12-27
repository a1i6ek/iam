import type { Attachment } from 'svelte/attachments';

export type Side = 'top' | 'bottom' | 'left' | 'right';

type Options = {
	side?: Side;
	align?: 'start' | 'center' | 'end';
	/** The space between the anchor and the popup, in pixels. */
	gap?: number;
	/** As wide as the anchor, and never narrower than this many pixels. */
	match?: number;
	/** The page was scrolled until the anchor was out of sight: close it. */
	onaway?: () => void;
};

const EDGE = 8;

const opposite: Record<Side, Side> = { top: 'bottom', bottom: 'top', left: 'right', right: 'left' };

/**
 * Shows a popup in the browser's top layer, beside its anchor, so no card or
 * dialog can clip it: `<div {@attach anchored(() => trigger)}>`.
 * It turns to the other side where there is no room, stays inside the window,
 * and follows its anchor as the page scrolls. `data-side` says where it went.
 * Its surface is the class `popover` (styles/controls.css).
 */
export function anchored(
	anchor: () => Element | null | undefined,
	{ side = 'bottom', align = 'start', gap = 4, match, onaway }: Options = {}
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

			// Measured at its full height, which would lose how far it is scrolled.
			const scrolled = popup.scrollTop;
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
			popup.scrollTop = scrolled;
		}

		function scroll(event: Event) {
			if (popup.contains(event.target as Node)) return;

			place();
			const at = anchor();
			if (!onaway || !at) return;
			const box = at.getBoundingClientRect();
			const seen = document.elementFromPoint(box.x + box.width / 2, box.y + box.height / 2);
			if (!at.contains(seen) && !popup.contains(seen)) onaway();
		}

		place();

		const sizes = new ResizeObserver(place);
		sizes.observe(popup);
		addEventListener('scroll', scroll, { capture: true, passive: true });
		addEventListener('resize', place);

		return () => {
			sizes.disconnect();
			removeEventListener('scroll', scroll, { capture: true });
			removeEventListener('resize', place);
			if (popup.matches(':popover-open')) popup.hidePopover();
		};
	};
}
