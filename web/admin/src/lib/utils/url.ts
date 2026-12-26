import { goto } from '$app/navigation';
import { page } from '$app/state';

export async function setSearchParams(
	changes: Record<string, string | string[] | undefined>
): Promise<void> {
	const url = new URL(page.url.href);

	for (const [key, value] of Object.entries(changes)) {
		url.searchParams.delete(key);
		for (const one of ([] as string[]).concat(value ?? [])) {
			if (one) url.searchParams.append(key, one);
		}
	}

	// The page's own address, changed only in its query.
	// eslint-disable-next-line svelte/no-navigation-without-resolve
	await goto(url, { reset: false });
}

export function debounce<Args extends unknown[]>(
	run: (...args: Args) => unknown,
	wait = 250
): (...args: Args) => void {
	let timer: ReturnType<typeof setTimeout> | undefined;

	return (...args) => {
		clearTimeout(timer);
		timer = setTimeout(() => run(...args), wait);
	};
}
