import { existsSync, readdirSync, readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';

const styles = new URL('./', import.meta.url);
const fonts = new URL('../assets/fonts/', import.meta.url);

const fontsCss = readFileSync(new URL('fonts.css', styles), 'utf8');
const themesCss = readFileSync(new URL('themes.css', styles), 'utf8');

const faces = [...fontsCss.matchAll(/@font-face \{(.*?)\}/gs)].map(([, body]) => ({
	family: /font-family: '([^']+)';/.exec(body)?.[1],
	url: /url\('\.\.\/assets\/fonts\/([^']+)'\)/.exec(body)?.[1],
	body
}));

const shipped = readdirSync(fonts, { recursive: true, encoding: 'utf8' }).filter((file) =>
	file.endsWith('.woff2')
);

describe('the shipped fonts', () => {
	it('are Geist and Geist Mono, variable, in Latin and Cyrillic', () => {
		expect(faces.map((face) => face.family)).toEqual([
			...Array(4).fill('Geist'),
			...Array(4).fill('Geist Mono')
		]);
		for (const face of faces) expect(face.body).toContain('font-weight: 100 900;');
	});

	it('cover Kyrgyz: ң, ө and ү are in the Cyrillic extension', () => {
		const extension = faces.find(
			(face) => face.url === 'geist/geist-cyrillic-ext-wght-normal.woff2'
		);
		for (const range of ['U+4A2-4A3', 'U+4AE-4AF', 'U+4E8-4E9']) {
			expect(extension?.body).toContain(range);
		}
	});

	it.each(faces)('$url is shipped, swapped in and limited to its alphabet', (face) => {
		expect(face.url && existsSync(new URL(face.url, fonts))).toBe(true);
		expect(face.body).toContain('font-display: swap;');
		expect(face.body).toMatch(/unicode-range:\s+U\+/);
	});

	it('ships no file the stylesheet does not use, and each licence', () => {
		expect(shipped.sort()).toEqual(faces.map((face) => face.url).sort());
		expect(existsSync(new URL('geist/OFL.txt', fonts))).toBe(true);
		expect(existsSync(new URL('geist-mono/OFL.txt', fonts))).toBe(true);
	});

	it("sets text in Geist and code in Geist Mono, the system's faces behind them", () => {
		expect(themesCss).toMatch(/--font-family-sans: 'Geist', -apple-system,/);
		expect(themesCss).toMatch(/--font-family-mono: 'Geist Mono', ui-monospace,/);
	});

	it('are declared only in fonts.css', () => {
		for (const file of readdirSync(styles).filter((name) => name.endsWith('.css'))) {
			if (file === 'fonts.css') continue;
			expect(readFileSync(new URL(file, styles), 'utf8'), file).not.toContain('@font-face');
		}
	});
});
