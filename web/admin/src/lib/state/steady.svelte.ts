import { untrack } from 'svelte';

/** How long something loads before it says so, and how long it says so at least. */
export const AFTER = 150;
export const LEAST = 400;

/**
 * Whether to show that something is loading, without a blink: an answer that
 * comes at once shows nothing, and what was shown stays long enough to read.
 */
export function steady(busy: () => boolean): { readonly shown: boolean } {
	let shown = $state(false);
	let since = 0;

	$effect(() => {
		const now = busy();
		if (now === untrack(() => shown)) return;

		const timer = setTimeout(
			() => {
				shown = now;
				since = performance.now();
			},
			now ? AFTER : Math.max(0, LEAST - (performance.now() - since))
		);
		return () => clearTimeout(timer);
	});

	return {
		get shown() {
			return shown;
		}
	};
}
