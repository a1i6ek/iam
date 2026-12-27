import type { IconName } from './icon';

export type SelectOption<Value extends string = string> = {
	value: Value;
	label?: string;
	description?: string;
	icon?: IconName;
	lang?: string;
	disabled?: boolean;
};

/** A list may name its options as plain strings. */
export function optionsOf<Value extends string>(
	options: readonly (Value | SelectOption<Value>)[]
): SelectOption<Value>[] {
	return options.map((option) => (typeof option === 'string' ? { value: option } : option));
}
