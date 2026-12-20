import { readdirSync, readFileSync } from 'node:fs';
import { describe, expect, it, vi } from 'vitest';
import { onImageError } from './image.js';

const source = new URL('../../', import.meta.url);

// The elements whose load and error events Svelte's server render replays
// with an inline handler (svelte/src/utils.js, LOAD_ERROR_ELEMENTS).
const replayed =
	/<(body|embed|iframe|img|link|object|script|style|track)\b[^>]*?\son(load|error)=/s;

const components = readdirSync(source, { recursive: true, encoding: 'utf8' }).filter((file) =>
	file.endsWith('.svelte')
);

describe('inline event handlers', () => {
	it.each(components)('%s renders none, which the CSP would refuse', (file) => {
		expect(readFileSync(new URL(file, source), 'utf8')).not.toMatch(replayed);
	});
});

function image(state: { complete: boolean; decodes: boolean }) {
	const listeners = new Map<string, () => void>();
	return {
		complete: state.complete,
		decode: () => (state.decodes ? Promise.resolve() : Promise.reject(new Error('broken'))),
		addEventListener: (type: string, listener: () => void) => listeners.set(type, listener),
		removeEventListener: (type: string) => listeners.delete(type),
		fire: (type: string) => listeners.get(type)?.()
	};
}

describe('onImageError', () => {
	it.each([
		{ name: 'an image that failed before hydration', complete: true, decodes: false, fails: 1 },
		{ name: 'an image that loaded before hydration', complete: true, decodes: true, fails: 0 },
		{ name: 'an image still loading', complete: false, decodes: false, fails: 0 }
	])('reports $name as it is', async ({ complete, decodes, fails }) => {
		const failed = vi.fn();
		onImageError(failed)(image({ complete, decodes }) as unknown as HTMLImageElement);
		await Promise.resolve();
		await Promise.resolve();
		expect(failed).toHaveBeenCalledTimes(fails);
	});

	it('reports an error after hydration, until it is detached', () => {
		const failed = vi.fn();
		const element = image({ complete: false, decodes: true });
		const detach = onImageError(failed)(element as unknown as HTMLImageElement);
		element.fire('error');
		expect(failed).toHaveBeenCalledOnce();
		if (typeof detach === 'function') detach();
		element.fire('error');
		expect(failed).toHaveBeenCalledOnce();
	});
});
