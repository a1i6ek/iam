import { describe, expect, it } from 'vitest';
import {
	CUSTOM_LIFETIME,
	INHERITED_LIFETIME,
	lifetimeChoice,
	lifetimeChoices,
	lifetimeMinutes
} from './lifetime';

describe('lifetimeChoices', () => {
	it('offers the presets up to the limit, then custom', () => {
		expect(lifetimeChoices(60).map((choice) => choice.value)).toEqual([
			'5',
			'10',
			'30',
			'60',
			CUSTOM_LIFETIME
		]);
		expect(lifetimeChoices(15).map((choice) => choice.value)).toEqual(['5', '10', CUSTOM_LIFETIME]);
	});

	it('offers what an empty lifetime uses first, when there is one', () =>
		expect(lifetimeChoices(60, "Each application's")[0]).toEqual({
			value: INHERITED_LIFETIME,
			label: "Each application's"
		}));
});

describe('lifetimeChoice', () => {
	const choices = lifetimeChoices(60, "Each application's");
	const tests: { name: string; minutes: string; want: string }[] = [
		{ name: 'a preset', minutes: '30', want: '30' },
		{ name: 'no minutes', minutes: '', want: INHERITED_LIFETIME },
		{ name: 'any other number', minutes: '45', want: CUSTOM_LIFETIME },
		{ name: 'a preset past the limit', minutes: '60', want: '60' }
	];

	for (const { name, minutes, want } of tests) {
		it(`shows ${name} as ${want}`, () => expect(lifetimeChoice(minutes, choices)).toBe(want));
	}

	it('shows no minutes as custom when nothing is inherited', () =>
		expect(lifetimeChoice('', lifetimeChoices(60))).toBe(CUSTOM_LIFETIME));
});

describe('lifetimeMinutes', () => {
	it('turns a choice back into minutes', () => {
		expect(lifetimeMinutes('30', '45')).toBe('30');
		expect(lifetimeMinutes(CUSTOM_LIFETIME, '45')).toBe('45');
		expect(lifetimeMinutes(INHERITED_LIFETIME, '45')).toBe('');
	});
});
