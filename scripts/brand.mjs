#!/usr/bin/env node
// The company's name, logo and browser icon, everywhere they are kept.
//
//   make brand                                      what they are now
//   make brand name="Acme"                          another name
//   make brand logo=logo.svg icon=icon.svg          another logo and icon
//
// Everything asked for is checked before anything is written. The slug (iam)
// is not a name people read: cookies, settings, token audiences and DNS
// records are built from it, so changing it signs everyone out and breaks
// what is connected. This never touches it.

import { existsSync, readFileSync, writeFileSync } from 'node:fs';
import { dirname, join, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const root = process.env.BRAND_ROOT ?? join(dirname(fileURLToPath(import.meta.url)), '..');
const { BRAND_NAME: name, BRAND_LOGO: logo, BRAND_ICON: icon } = process.env;

const apps = ['admin', 'auth', 'my'];
const brandFiles = apps.map((app) => `web/${app}/src/lib/brand.ts`);
const logoFiles = apps.map((app) => `web/${app}/src/lib/assets/app-logo.svg`);
const drawnFiles = ['web/ui', ...apps.map((app) => `web/${app}/src/lib/ui`)].map(
	(folder) => `${folder}/lib/logo.ts`
);
const iconFiles = [
	'internal/brand/favicon.svg',
	...apps.map((app) => `web/${app}/src/lib/assets/favicon.svg`)
];

const read = (file) => readFileSync(join(root, file), 'utf8');
const companyLine = /^(\tcompany: )(?:'((?:[^'\\]|\\.)*)'|"((?:[^"\\]|\\.)*)")(,?)$/m;

class Refused extends Error {}
const refuse = (why) => {
	throw new Refused(why);
};

function companyIn(file) {
	const found = companyLine.exec(read(file));
	if (!found) refuse(`${file} has no "company: '…'" line`);
	return (found[2] ?? found[3]).replace(/\\(.)/g, '$1');
}

/** As Prettier writes it: single quotes, unless that would take more escaping. */
function quoted(text) {
	const escaped = text.replaceAll('\\', '\\\\');
	return text.includes("'") && !text.includes('"')
		? `"${escaped}"`
		: `'${escaped.replaceAll("'", "\\'")}'`;
}

function checkedName(text) {
	const clean = text.trim().replace(/ +/g, ' ');
	if (!clean) refuse('the name is empty');
	if ([...clean].length > 60) refuse('the name is over 60 characters');
	if (/\p{C}|[\u2028\u2029]/u.test(clean)) refuse('the name holds a character that does not print');
	return clean;
}

function svgAt(path, what) {
	const file = resolve(process.env.BRAND_FROM ?? process.cwd(), path);
	if (!existsSync(file)) refuse(`there is no ${what} at ${file}`);

	const source = readFileSync(file, 'utf8')
		.replace(/^\uFEFF/, '')
		.replace(/<!--[\s\S]*?-->|<\?[\s\S]*?\?>|<!DOCTYPE[^>]*>/gi, '')
		.trim();
	if (!/^<svg[\s>]/.test(source)) refuse(`${path} is not an SVG`);
	if (source.length > 200_000) refuse(`${path} is over 200 KB: simplify it`);
	return source;
}

const attributesOf = (tag) =>
	Object.fromEntries(
		[...tag.matchAll(/([\w:-]+)\s*=\s*(?:"([^"]*)"|'([^']*)')/g)].map((each) => [
			each[1],
			each[2] ?? each[3]
		])
	);

function boxOf(source, path) {
	const svg = attributesOf(/^<svg[^>]*>/.exec(source)?.[0] ?? '');
	const box = svg.viewBox
		? svg.viewBox.trim().split(/[\s,]+/).map(Number)
		: [0, 0, parseFloat(svg.width), parseFloat(svg.height)];
	if (box.length !== 4 || box.some((one) => !Number.isFinite(one)) || box[2] <= 0 || box[3] <= 0) {
		refuse(`${path} has no viewBox`);
	}
	return box;
}

function rgbOf(colour) {
	const hex = /^#([\da-f]{3}|[\da-f]{6})$/i.exec(colour)?.[1];
	if (hex) {
		const full = hex.length === 3 ? [...hex].map((one) => one + one).join('') : hex;
		return [0, 2, 4].map((at) => parseInt(full.slice(at, at + 2), 16));
	}
	const rgb = /^rgb\(\s*(\d+)[\s,]+(\d+)[\s,]+(\d+)\s*\)$/i.exec(colour);
	if (rgb) return rgb.slice(1).map(Number);
	return { black: [0, 0, 0], white: [255, 255, 255], currentcolor: [0, 0, 0] }[
		colour.toLowerCase()
	];
}

/**
 * A logo as the pages draw it, inline, so it follows the theme. Each outline
 * is a part: "mark" takes the brand's colour, "letter" stands on the mark, and
 * "word" takes the text's. A class of that name says so; else its fill does:
 * white on a coloured mark is a letter, a grey or black is the word.
 */
function logoFrom(path) {
	const source = svgAt(path, 'logo');
	const [x, y, width, height] = boxOf(source, path);

	const css = [...source.matchAll(/<style[^>]*>([\s\S]*?)<\/style>/g)]
		.map((each) => each[1].replace(/@media[^{]*\{(?:[^{}]*\{[^{}]*\})*[^{}]*\}/g, ''))
		.join('\n');
	const classFill = (list = '') =>
		list
			.split(/\s+/)
			.map((one) => one && css.match(new RegExp(`\\.${one}\\b[^{]*\\{[^}]*fill:\\s*([^;}]+)`))?.[1])
			.find(Boolean);

	const drawing = source.replace(/<(style|title|desc|metadata)\b[^>]*>[\s\S]*?<\/\1>/g, '');
	const groups = [];
	const outlines = [];

	for (const [tag, closing, element] of drawing.matchAll(/<(\/?)([\w:-]+)[^>]*>/g)) {
		if (closing) {
			if (element === 'g') groups.pop();
			continue;
		}
		const own = attributesOf(tag);
		const styled = (what) => new RegExp(`(?:^|;)\\s*${what}:\\s*([^;]+)`).exec(own.style ?? '')?.[1];
		const fill = (styled('fill') ?? classFill(own.class) ?? own.fill)?.trim();
		const stroke = (styled('stroke') ?? own.stroke ?? 'none').trim();

		if (own.transform) refuse(`${path} moves a <${element}> with a transform: flatten it first`);
		if (element === 'svg') continue;
		if (element === 'defs' && tag.endsWith('/>')) continue;
		if (stroke !== 'none') refuse(`${path} draws a line: turn strokes into outlines first`);
		if (element === 'g') {
			if (!tag.endsWith('/>')) groups.push(fill);
			continue;
		}
		if (element !== 'path') {
			refuse(`${path} holds a <${element}>: only <path> is drawn, so turn everything into outlines`);
		}
		if (!own.d || !/^[MmLlHhVvCcSsQqTtAaZzeE\d\s.,+-]+$/.test(own.d)) {
			refuse(`${path} has a <path> with no outline that can be read`);
		}

		const colour = fill ?? groups.findLast(Boolean) ?? 'black';
		if (colour === 'none') continue;
		const rgb = rgbOf(colour);
		const named = (own.class ?? '')
			.split(/\s+/)
			.find((one) => ['mark', 'letter', 'word'].includes(one));
		if (!named && !rgb) refuse(`${path} fills a <path> with "${colour}": use a plain colour`);

		outlines.push({
			named,
			grey: rgb ? Math.max(...rgb) - Math.min(...rgb) < 24 : false,
			white: rgb ? Math.min(...rgb) > 240 : false,
			evenodd: (styled('fill-rule') ?? own['fill-rule']) === 'evenodd',
			d: own.d.trim().replace(/\s+/g, ' ')
		});
	}
	if (outlines.length === 0) refuse(`${path} draws nothing`);

	const coloured = outlines.some((one) => one.named === 'mark' || (!one.named && !one.grey));
	const paths = outlines.map(({ named, grey, white, evenodd, d }) => ({
		part: named ?? (!grey ? 'mark' : white && coloured ? 'letter' : 'word'),
		evenodd,
		d
	}));
	return { viewBox: [x, y, width, height].join(' '), width, height, paths };
}

const logoSvg = ({ viewBox, width, height, paths }) => `<svg width="${width}" height="${height}" viewBox="${viewBox}" fill="none" xmlns="http://www.w3.org/2000/svg">
<style>
.mark { fill: #2475d6; }
.letter { fill: #fff; }
.word { fill: #000; }
@media (prefers-color-scheme: dark) {
.mark { fill: #529ef4; }
.word { fill: #e1e3e6; }
}
</style>
${paths.map(({ part, evenodd, d }) => `<path class="${part}"${evenodd ? ' fill-rule="evenodd"' : ''} d="${d}"/>`).join('\n')}
</svg>
`;

const logoTs = ({ viewBox, width, height, paths }) => `/* Written by \`make brand logo=…\`, from the SVG it was given. */

export type LogoPath = {
	/** mark: the brand's colour. letter: what stands on the mark. word: the text's. */
	part: 'mark' | 'letter' | 'word';
	evenodd?: boolean;
	d: string;
};

export const LOGO: { viewBox: string; width: number; height: number; paths: LogoPath[] } = {
	viewBox: '${viewBox}',
	width: ${width},
	height: ${height},
	paths: [
${paths
	.map(
		({ part, evenodd, d }) =>
			`\t\t{\n\t\t\tpart: '${part}',\n${evenodd ? '\t\t\tevenodd: true,\n' : ''}\t\t\td: '${d}'\n\t\t}`
	)
	.join(',\n')}
	]
};
`;

/** A browser icon is served as it is, so nothing in it may run or call out. */
function iconFrom(path) {
	const source = svgAt(path, 'icon');
	const [, , width, height] = boxOf(source, path);
	if (width / height < 0.7 || width / height > 1.4) refuse(`${path} is not near enough square`);
	if (
		/<(script|foreignObject|image|iframe|a)\b/i.test(source) ||
		/\son\w+\s*=/i.test(source) ||
		/href\s*=\s*["'](?!#)/i.test(source) ||
		/@import|url\(\s*["']?(?!["']?#)/i.test(source)
	) {
		refuse(`${path} holds a script, a picture or a link: an icon is shapes alone`);
	}
	return `${source}\n`;
}

function show() {
	const names = [...new Set(brandFiles.map(companyIn))];
	const slug = /^\tslug: '([^']+)'/m.exec(read(brandFiles[0]))?.[1];
	const drawn = /viewBox: '([^']+)'/.exec(read(drawnFiles[0]))?.[1];
	console.log(`name   ${names.join(' / ')}${names.length > 1 ? '   (the apps differ: set it again)' : ''}`);
	console.log(`logo   ${drawnFiles[0]} (${drawn})`);
	console.log(`icon   ${iconFiles[1]}`);
	console.log(`slug   ${slug}   (cookies, settings and token audiences: not changed here)`);
	console.log('\nmake brand name="Acme" logo=path/to/logo.svg icon=path/to/icon.svg');
}

try {
	if (name === undefined && logo === undefined && icon === undefined) {
		show();
		process.exit();
	}

	const writes = new Map();
	const said = [];

	if (name !== undefined) {
		const next = checkedName(name);
		const before = companyIn(brandFiles[0]);
		for (const file of brandFiles) {
			companyIn(file);
			writes.set(
				file,
				read(file).replace(companyLine, (...found) => `${found[1]}${quoted(next)}${found[4]}`)
			);
		}
		said.push(`name   ${before} → ${next}`);
	}
	if (logo !== undefined) {
		const drawn = logoFrom(logo);
		for (const file of logoFiles) writes.set(file, logoSvg(drawn));
		for (const file of drawnFiles) writes.set(file, logoTs(drawn));
		const parts = drawn.paths.map(({ part }) => part).join(', ');
		said.push(`logo   ${logo}, ${drawn.width} × ${drawn.height}, drawn as: ${parts}`);
	}
	if (icon !== undefined) {
		const drawn = iconFrom(icon);
		for (const file of iconFiles) writes.set(file, drawn);
		said.push(`icon   ${icon}`);
	}

	const changed = [...writes].filter(([file, text]) => !existsSync(join(root, file)) || read(file) !== text);
	for (const [file, text] of changed) writeFileSync(join(root, file), text);

	console.log(said.join('\n'));
	console.log(changed.length ? `\nWrote ${changed.length} files:` : '\nNothing to change.');
	for (const [file] of changed) console.log(`  ${file}`);

	if (name !== undefined && logo === undefined && changed.length) {
		console.log('\nThe logo is a drawing and still spells the old name: give the new one with logo=…');
	}
	if (changed.length) {
		console.log('\nThen: make check, and build the apps again. The name on emails is the');
		console.log("organisation's, set in the admin panel (Settings) or IAM_ORGANIZATION_NAME.");
	}
} catch (error) {
	if (!(error instanceof Refused)) throw error;
	console.error(`brand: ${error.message}. Nothing was changed.`);
	process.exit(1);
}
