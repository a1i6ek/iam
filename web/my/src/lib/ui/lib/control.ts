import type { IconName } from './icon';

export type Size = 'sm' | 'md' | 'lg';

/** solid: the one main action. soft: a quieter filled one. outline: beside a
 *  solid. ghost: in a toolbar or a row. link: inside a sentence. */
export type Variant = 'solid' | 'soft' | 'outline' | 'ghost' | 'link';

export type ColorPalette = 'neutral' | 'danger' | 'success' | 'info' | 'warning';

/** What Button and IconButton both take. */
export type ControlProps = {
	size?: Size;
	variant?: Variant;
	colorPalette?: ColorPalette;
	/** Turns a spinner over it, its width kept, and refuses a second press. */
	loading?: boolean;
	disabled?: boolean;
	/** Round, as a dialog's close button. */
	rounded?: boolean;
	/** On or off, for a button that stays pressed. */
	pressed?: boolean;
	/** Makes it a link, drawn the same. */
	href?: string;
	target?: string;
	rel?: string;
	download?: string | boolean;
	icon?: IconName;
};
