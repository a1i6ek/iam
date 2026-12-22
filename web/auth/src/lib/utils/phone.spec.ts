import { getCountries } from 'libphonenumber-js';
import { describe, expect, it, vi } from 'vitest';
import { COUNTRY_NAMES, OVERRIDES } from './country-names';
import { countryList, exampleOf, flagOf, readStored, readTyped, startingCountry } from './phone';

describe('readTyped', () => {
	it.each([
		['a Kyrgyz number as typed', '555123456', 'KG', '+996555123456', true, undefined],
		['with spaces and dashes', '555 12-34-56', 'KG', '+996555123456', true, undefined],
		['too short to send', '5551', 'KG', '+9965551', false, undefined],
		['an international number', '+7 916 123 45 67', 'KG', '+79161234567', true, 'RU'],
		['00 for the +', '0077011234567', 'KG', '+77011234567', true, 'KZ'],
		['nothing', '', 'KG', '', false, undefined]
	] as const)('%s', (_, text, country, e164, possible, named) => {
		const typed = readTyped(text, country);
		expect(typed.e164).toBe(e164);
		expect(typed.possible).toBe(possible);
		expect(typed.country).toBe(named);
	});

	it('groups the digits as the country writes them', () => {
		expect(readTyped('555123456', 'KG').display).toBe('555 123 456');
	});
});

describe('countryList', () => {
	it('keeps the order the panel gave, and drops what is no country', () => {
		expect(countryList('en', ['RU', 'XX', 'KG']).map((country) => country.code)).toEqual([
			'RU',
			'KG'
		]);
	});

	it('names every country in the page language, by name, with its code', () => {
		const list = countryList('en');
		const kyrgyzstan = list.find((country) => country.code === 'KG');
		expect(list.length).toBeGreaterThan(200);
		expect(kyrgyzstan).toMatchObject({ name: 'Kyrgyzstan', dial: '+996', flag: flagOf('KG') });
	});

	it('names Kyrgyzstan by its own name in every shipped language', () => {
		for (const [language, name] of [
			['en', 'Kyrgyzstan'],
			['ru', 'Кыргызстан'],
			['ky', 'Кыргызстан']
		]) {
			expect(countryList(language, ['KG'])[0]?.name).toBe(name);
		}
	});

	it.each(['en', 'ru', 'ky'])(
		'names every country in %s without the browser, as CLDR does but for the overrides',
		(language) => {
			// Node carries all of CLDR. Should this fail after an update, regenerate
			// country-names.ts from Intl.DisplayNames, keeping OVERRIDES.
			const cldr = new Intl.DisplayNames([language], { type: 'region', fallback: 'none' });
			for (const code of getCountries()) {
				expect(COUNTRY_NAMES[language]?.[code], code).toBe(
					OVERRIDES[language]?.[code] ?? cldr.of(code)
				);
			}
		}
	);

	it('names countries in Kyrgyz where the browser has no Kyrgyz', () => {
		const DisplayNames = Intl.DisplayNames;
		// As Chrome: asked for Kyrgyz, it answers in English.
		const english = vi.spyOn(Intl, 'DisplayNames').mockImplementation(function (_, options) {
			return new DisplayNames(['en'], options);
		});
		expect(new Intl.DisplayNames(['ky'], { type: 'region' }).of('US')).toBe('United States');
		expect(countryList('ky', ['KZ', 'US']).map((country) => country.name)).toEqual([
			'Казакстан',
			'Кошмо Штаттар'
		]);
		english.mockRestore();
	});
});

describe('startingCountry', () => {
	const list = countryList('en', ['KZ', 'RU', 'KG']);

	it('starts on the panel pick, then the language, then the first', () => {
		expect(startingCountry(list, 'KG', 'ru')).toBe('KG');
		expect(startingCountry(list, '', 'ru')).toBe('RU');
		expect(startingCountry(list, '', 'en')).toBe('KZ');
	});
});

describe('readStored', () => {
	it('shows a stored number in its country', () => {
		expect(readStored('+996555123456')).toEqual({ country: 'KG', display: '555 123 456' });
	});
});

describe('exampleOf', () => {
	it('is written as the field shows it', () => {
		expect(exampleOf('KG')).toMatch(/^\d{3} \d{3} \d{3}$/);
	});
});
