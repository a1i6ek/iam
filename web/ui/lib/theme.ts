export type Theme = 'light' | 'dark';

export function isTheme(value: unknown): value is Theme {
	return value === 'light' || value === 'dark';
}

function systemTheme(): Theme {
	return matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
}

export function currentTheme(): Theme {
	const chosen = document.documentElement.dataset.theme;
	return isTheme(chosen) ? chosen : systemTheme();
}

const REVEAL_MS = 450;

/** Draws the page in the theme, spreading from the button pressed; `remember`
 *  keeps the choice, which is the app's to do. */
export async function switchTheme(
	after: Theme,
	remember: (theme: Theme) => void,
	from?: HTMLElement
): Promise<void> {
	const root = document.documentElement;
	const before = currentTheme();

	const apply = () => {
		root.dataset.theme = after;
		remember(after);
	};

	const still = matchMedia('(prefers-reduced-motion: reduce)').matches;
	if (before === after || !document.startViewTransition || still || document.hidden) {
		apply();
		return;
	}

	const box = from?.getBoundingClientRect();
	const x = box ? box.left + box.width / 2 : innerWidth / 2;
	const y = box ? box.top + box.height / 2 : 0;
	const radius = Math.hypot(Math.max(x, innerWidth - x), Math.max(y, innerHeight - y));

	root.dataset.switching = 'theme';
	const transition = document.startViewTransition(apply);
	try {
		await transition.ready;
		root.animate(
			{
				clipPath: [`circle(0px at ${x}px ${y}px)`, `circle(${radius}px at ${x}px ${y}px)`]
			},
			{
				duration: REVEAL_MS,
				easing: 'cubic-bezier(0.4, 0, 0.2, 1)',
				pseudoElement: '::view-transition-new(root)'
			}
		);
		await transition.finished;
	} catch {
		// Skipped by another transition: the theme is still applied.
	} finally {
		delete root.dataset.switching;
	}
}
