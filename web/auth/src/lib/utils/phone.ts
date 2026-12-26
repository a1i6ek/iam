import {
	AsYouType,
	getCountries,
	getCountryCallingCode,
	getExampleNumber,
	parsePhoneNumberFromString,
	type CountryCode
} from 'libphonenumber-js';
import examples from 'libphonenumber-js/mobile/examples';
import { COUNTRY_NAMES } from './country-names';

export type { CountryCode };

export type Country = {
	code: CountryCode;
	name: string;
	dial: string;
	flag: string;
};

const KNOWN = new Set<string>(getCountries());

function isCountry(code: string): code is CountryCode {
	return KNOWN.has(code);
}

export function flagOf(code: string): string {
	return [...code.toUpperCase()]
		.map((letter) => String.fromCodePoint(0x1f1e6 + letter.charCodeAt(0) - 65))
		.join('');
}

export function countryList(language: string, only: readonly string[] = []): Country[] {
	let names: Intl.DisplayNames | null = null;
	try {
		names = new Intl.DisplayNames([language, 'en'], { type: 'region' });
	} catch {
		names = null;
	}

	const codes = only.length > 0 ? only.filter(isCountry) : getCountries();
	const list = codes.map((code) => ({
		code,
		name: COUNTRY_NAMES[language]?.[code] ?? names?.of(code) ?? code,
		dial: `+${getCountryCallingCode(code)}`,
		flag: flagOf(code)
	}));

	return only.length > 0 ? list : list.sort((a, b) => a.name.localeCompare(b.name, language));
}

export function startingCountry(
	list: readonly Country[],
	preferred: string,
	language: string
): CountryCode {
	const byLanguage: Record<string, string> = { ky: 'KG', ru: 'RU', en: 'US' };
	for (const code of [preferred, byLanguage[language] ?? '']) {
		const found = list.find((country) => country.code === code);
		if (found) return found.code;
	}
	return list[0]?.code ?? 'KG';
}

export type Typed = {
	display: string;
	e164: string;
	possible: boolean;
	country?: CountryCode;
};

export function readTyped(text: string, country: CountryCode): Typed {
	const trimmed = text.trim();
	const international = trimmed.startsWith('+') || trimmed.startsWith('00');

	if (international) {
		const asTyped = '+' + trimmed.replace(/^\+|^00/, '').replace(/\D/g, '');
		const formatter = new AsYouType();
		formatter.input(asTyped);
		const named = formatter.getCountry();
		if (named) {
			const national = formatter.getNationalNumber();
			return { ...readTyped(national, named), country: named };
		}
		return { display: trimmed, e164: asTyped.length > 1 ? asTyped : '', possible: false };
	}

	const digits = trimmed.replace(/\D/g, '');
	if (digits === '') return { display: '', e164: '', possible: false };

	// Formatted as an international number, then shown without its +code,
	// which the country button already says: national formats would add a
	// trunk prefix (0555 for Kyrgyzstan) nobody types after +996.
	const dial = `+${getCountryCallingCode(country)}`;
	const formatter = new AsYouType(country);
	const grouped = formatter.input(dial + digits);
	const number = formatter.getNumber();

	return {
		display: withoutDial(grouped, dial) || digits,
		e164: number?.number ?? dial + digits,
		possible: number?.isPossible() ?? false
	};
}

export function readStored(e164: string): { country: CountryCode; display: string } | null {
	const parsed = parsePhoneNumberFromString(e164);
	if (!parsed?.country) return null;
	return {
		country: parsed.country,
		display: withoutDial(parsed.formatInternational(), `+${parsed.countryCallingCode}`)
	};
}

export function exampleOf(country: CountryCode): string {
	const example = getExampleNumber(country, examples);
	return example
		? withoutDial(example.formatInternational(), `+${example.countryCallingCode}`)
		: '';
}

function withoutDial(formatted: string, dial: string): string {
	return formatted.startsWith(dial) ? formatted.slice(dial.length).trim() : formatted;
}
