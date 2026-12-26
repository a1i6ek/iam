import type { SelectPositioningOptions } from '@ark-ui/svelte/select';
import { fieldAnchor } from './field';
import type { IconName } from './icon';

export type SelectOption<Value extends string = string> = {
	value: Value;
	label?: string;
	description?: string;
	icon?: IconName;
	disabled?: boolean;
};

export function openFromLabel(event: MouseEvent): void {
	event.preventDefault();
	openFrom(event.currentTarget as HTMLElement);
}

export function openFromBox(event: MouseEvent): void {
	if (event.target === event.currentTarget) openFrom(event.currentTarget as HTMLElement);
}

function openFrom(element: HTMLElement): void {
	const root = element.closest('[data-scope="select"][data-part="root"]');
	const trigger = root?.querySelector<HTMLButtonElement>(
		'[data-scope="select"][data-part="trigger"]'
	);
	if (!trigger || trigger.disabled || trigger.dataset.readonly !== undefined) return;
	trigger.click();
}

export const listPositioning: SelectPositioningOptions = {
	sameWidth: true,
	gutter: 4,
	getAnchorRect: fieldAnchor
};
