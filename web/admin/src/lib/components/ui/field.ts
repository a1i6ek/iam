import type { SelectPositioningOptions } from '@ark-ui/svelte/select';

export const fieldAnchor: NonNullable<SelectPositioningOptions['getAnchorRect']> = (element) => {
	if (!element) return null;
	const box = element instanceof Element ? element.closest('.field-box') : null;
	return (box ?? element).getBoundingClientRect();
};
