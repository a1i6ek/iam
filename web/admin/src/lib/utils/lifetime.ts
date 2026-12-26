/** An access token's usual lifetimes, in minutes: up to an hour, as VK ID's, the server's limit. */
const ACCESS_LIFETIMES = [
	{ minutes: 5, label: '5 min' },
	{ minutes: 10, label: '10 min', description: 'Default' },
	{ minutes: 30, label: '30 min' },
	{ minutes: 60, label: '1 hour' }
];

export const CUSTOM_LIFETIME = 'custom';

export const INHERITED_LIFETIME = 'inherited';

export type LifetimeChoice = { value: string; label: string; description?: string };

export function lifetimeChoices(maxMinutes: number, inherited?: string): LifetimeChoice[] {
	const presets = ACCESS_LIFETIMES.filter(({ minutes }) => minutes <= maxMinutes).map(
		({ minutes, ...rest }) => ({ value: String(minutes), ...rest })
	);
	return [
		...(inherited ? [{ value: INHERITED_LIFETIME, label: inherited }] : []),
		...presets,
		{ value: CUSTOM_LIFETIME, label: 'Custom' }
	];
}

export function lifetimeChoice(minutes: string, choices: LifetimeChoice[]): string {
	const value = minutes.trim() === '' ? INHERITED_LIFETIME : minutes.trim();
	return value !== CUSTOM_LIFETIME && choices.some((choice) => choice.value === value)
		? value
		: CUSTOM_LIFETIME;
}

export function lifetimeMinutes(choice: string, typed: string): string {
	if (choice === INHERITED_LIFETIME) return '';
	return choice === CUSTOM_LIFETIME ? typed : choice;
}
