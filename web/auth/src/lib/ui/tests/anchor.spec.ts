// @vitest-environment jsdom
import { afterEach, describe, expect, it, vi } from 'vitest';
import { anchored } from '../lib/anchor';

describe('a popup beside its anchor', () => {
	let cleanup: (() => void) | void;
	afterEach(() => {
		cleanup?.();
		document.body.replaceChildren();
		vi.unstubAllGlobals();
	});

	/** What the page shows at the anchor's middle. */
	function render(seen: (anchor: Element) => Element | null) {
		vi.stubGlobal(
			'ResizeObserver',
			class {
				observe() {}
				disconnect() {}
			}
		);
		const anchor = document.createElement('button');
		const popup = document.createElement('div');
		popup.append(document.createElement('ul'));
		popup.showPopover = popup.hidePopover = () => {};
		vi.spyOn(popup, 'matches').mockReturnValue(false);
		document.body.append(anchor, popup);
		document.elementFromPoint = () => seen(anchor);

		const onaway = vi.fn();
		cleanup = anchored(() => anchor, { onaway })(popup);
		return { popup, onaway };
	}

	it('stays while its anchor can be seen', () => {
		const { onaway } = render((anchor) => anchor);
		document.dispatchEvent(new Event('scroll'));
		expect(onaway).not.toHaveBeenCalled();
	});

	it('goes once the page was scrolled past its anchor', () => {
		const { onaway } = render(() => document.body);
		document.dispatchEvent(new Event('scroll'));
		expect(onaway).toHaveBeenCalledOnce();
	});

	it('is not placed again by its own scrolling', () => {
		const { popup, onaway } = render(() => document.body);
		popup.style.top = '1px';
		popup.dispatchEvent(new Event('scroll'));
		popup.firstElementChild!.dispatchEvent(new Event('scroll'));
		expect(popup.style.top).toBe('1px');
		expect(onaway).not.toHaveBeenCalled();
	});
});
