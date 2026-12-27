import { readdirSync, readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';

// Run from an app's copy, this reads the whole app: src/lib/ui/tests is three down.
const src = new URL('../../../', import.meta.url);
const files = readdirSync(src, { recursive: true, encoding: 'utf8' })
	.filter((file) => /\.(svelte|css|ts)$/.test(file) && !file.endsWith('.spec.ts'))
	.map((file) => ({ file, text: readFileSync(new URL(file, src), 'utf8') }));

const found = (pattern: RegExp) =>
	files.flatMap(({ file, text }) =>
		[...text.matchAll(pattern)].map(([, name]) => ({ file, name }))
	);

describe('the tokens', () => {
	it('exist wherever one is used: a misspelt one draws nothing, and says nothing', () => {
		const made = new Set(found(/(--[\w-]+)['"]?\s*[:=]/g).map(({ name }) => name));
		const missing = found(/var\(\s*(--[\w-]+)\s*\)/g).filter(({ name }) => !made.has(name));

		expect(made.size).toBeGreaterThan(100);
		expect(missing).toEqual([]);
	});

	it('leave a field’s fill to its ground', () => {
		const raw = found(/var\((--vk-field(?:-hover)?|--vk-segment-track)\)/g)
			.filter(({ file }) => file.endsWith('.svelte') || file.endsWith('controls.css'))
			// It stands on the header, white on every page.
			.filter(({ file }) => !file.endsWith('HeaderSearch.svelte'));

		expect(raw).toEqual([]);
	});
});
