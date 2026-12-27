import { existsSync, readdirSync, readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';

const styles = new URL('./', import.meta.url);
const fonts = new URL('../assets/fonts/', import.meta.url);

const fontsCss = readFileSync(new URL('fonts.css', styles), 'utf8');
const tokensCss = readFileSync(new URL('../ui/styles/tokens.css', styles), 'utf8');

const faces = [...fontsCss.matchAll(/@font-face \{(.*?)\}/gs)].map(([, body]) => ({
	family: /font-family: '([^']+)';/.exec(body)?.[1],
	url: /url\('\.\.\/assets\/fonts\/([^']+)'\)/.exec(body)?.[1],
	body
}));

const shipped = readdirSync(fonts, { recursive: true, encoding: 'utf8' }).filter((file) =>
	file.endsWith('.woff2')
);

describe('the shipped fonts', () => {
	it('are Inter, variable, in Latin and Cyrillic', () => {
		expect(faces.map((face) => face.family)).toEqual(Array(4).fill('Inter'));
		for (const face of faces) expect(face.body).toContain('font-weight: 100 900;');
	});

	it.each(['ң', 'ө', 'ү'])('cover Kyrgyz: %s is in a face', (letter) => {
		const point = letter.codePointAt(0)!;
		const covered = faces.some((face) =>
			[...face.body.matchAll(/U\+([0-9A-F]+)(?:-([0-9A-F]+))?/gi)].some(([, from, to]) => {
				const start = parseInt(from, 16);
				return point >= start && point <= parseInt(to ?? from, 16);
			})
		);
		expect(covered).toBe(true);
	});

	it.each(faces)('$url is shipped, swapped in and limited to its alphabet', (face) => {
		expect(face.url && existsSync(new URL(face.url, fonts))).toBe(true);
		expect(face.body).toContain('font-display: swap;');
		expect(face.body).toMatch(/unicode-range:\s+U\+/);
	});

	it('ships no file the stylesheet does not use, and its licence', () => {
		expect(shipped.sort()).toEqual(faces.map((face) => face.url).sort());
		expect(existsSync(new URL('inter/OFL.txt', fonts))).toBe(true);
	});

	// Consolas is Microsoft's and cannot be shipped: it is named first, and
	// the system's monospace stands in where it is not installed.
	it("sets text in Inter and code in Consolas, the system's faces behind them", () => {
		expect(tokensCss).toMatch(/--font-family-sans:\s+'Inter', -apple-system,/);
		expect(tokensCss).toMatch(/--font-family-mono:\s+Consolas, ui-monospace,/);
	});

	it('are declared only in fonts.css', () => {
		for (const file of readdirSync(styles).filter((name) => name.endsWith('.css'))) {
			if (file === 'fonts.css') continue;
			expect(readFileSync(new URL(file, styles), 'utf8'), file).not.toContain('@font-face');
		}
	});
});
