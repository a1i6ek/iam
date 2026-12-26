export type Theme = 'light' | 'dark';

export function isTheme(value: unknown): value is Theme {
	return value === 'light' || value === 'dark';
}

export function currentTheme(): Theme {
	const chosen = document.documentElement.dataset.theme;
	if (isTheme(chosen)) return chosen;
	return matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
}
