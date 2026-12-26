import { cn } from '#lib/utils.js';
import { buttonVariants } from '#lib/components/shadcn/button/index.js';
import type { IconName } from './icon';

export type Size = 'sm' | 'md' | 'lg';

export type Variant = 'solid' | 'subtle' | 'outline' | 'ghost' | 'plain' | 'link';

export type ColorPalette = 'neutral' | 'danger' | 'success' | 'info' | 'warning';

export type ControlProps = {
	size?: Size;
	variant?: Variant;
	colorPalette?: ColorPalette;
	loading?: boolean;
	disabled?: boolean;
	icon?: IconName;
};

const shape = {
	solid: 'default',
	subtle: 'secondary',
	outline: 'outline',
	ghost: 'ghost',
	plain: 'ghost',
	link: 'link'
} as const;

const sized = { sm: 'sm', md: 'default', lg: 'lg' } as const;
const iconSized = { sm: 'icon-sm', md: 'icon', lg: 'icon-lg' } as const;

// A palette other than neutral recolours the variant shadcn draws.
const tone: Record<Exclude<ColorPalette, 'neutral'>, Record<Variant, string>> = {
	danger: {
		solid: 'bg-destructive text-white hover:bg-destructive/90 focus-visible:ring-destructive/30',
		subtle: buttonVariants({ variant: 'destructive' }),
		outline: 'text-destructive hover:text-destructive hover:bg-destructive/10',
		ghost: 'text-destructive hover:text-destructive hover:bg-destructive/10',
		plain: 'text-destructive hover:text-destructive hover:bg-destructive/10',
		link: 'text-destructive'
	},
	success: colored('--color-success'),
	info: colored('--color-info'),
	warning: colored('--color-warning')
};

function colored(color: string): Record<Variant, string> {
	const text = `text-(${color}) hover:text-(${color})`;
	return {
		solid: `bg-(${color}) text-white hover:bg-(${color})/90 hover:text-white`,
		subtle: `${text} bg-(${color})/10 hover:bg-(${color})/15`,
		outline: text,
		ghost: `${text} hover:bg-(${color})/10`,
		plain: `${text} hover:bg-(${color})/10`,
		link: text
	};
}

/** The classes of a button-shaped control: shadcn's button in a panel variant. */
export function controlClass({
	variant = 'solid',
	colorPalette = 'neutral',
	size = 'md',
	iconOnly = false,
	block = false
}: {
	variant?: Variant;
	colorPalette?: ColorPalette;
	size?: Size;
	iconOnly?: boolean;
	block?: boolean;
}) {
	return cn(
		'control',
		buttonVariants({ variant: shape[variant], size: iconOnly ? iconSized[size] : sized[size] }),
		colorPalette !== 'neutral' && tone[colorPalette][variant],
		variant === 'plain' && !iconOnly && 'h-auto px-1',
		variant === 'link' && 'h-auto px-0',
		block && 'w-full',
		'[&>i]:leading-none [&>i]:text-base'
	);
}
