import type { Organization, OrganizationSettings } from '#lib/api/index.js';
import { ORGANIZATION_LOGO } from '#lib/constants.js';

export function settingsOf({
	created_at,
	logo_version,
	...settings
}: Organization): OrganizationSettings {
	void created_at;
	void logo_version;
	return settings;
}

export function tidy(form: OrganizationSettings): OrganizationSettings {
	return {
		name: form.name.trim(),
		slug: form.slug.trim().toLowerCase(),
		support_email: form.support_email.trim(),
		support_phone: form.support_phone.trim(),
		terms_url: form.terms_url.trim(),
		privacy_url: form.privacy_url.trim(),
		timezone: form.timezone
	};
}

export function changed(input: OrganizationSettings, saved: Organization): boolean {
	return Object.entries(input).some(
		([key, value]) => value !== saved[key as keyof OrganizationSettings]
	);
}

export function publicDetails(input: OrganizationSettings): { label: string; filled: boolean }[] {
	return [
		{ label: 'Support email', filled: input.support_email !== '' },
		{ label: 'Support number', filled: input.support_phone !== '' },
		{ label: 'Terms', filled: input.terms_url !== '' },
		{ label: 'Privacy policy', filled: input.privacy_url !== '' }
	];
}

export function timezoneOptions(saved: string): { value: string; label: string }[] {
	const zones = ['UTC', saved, ...Intl.supportedValuesOf('timeZone')];
	return zones
		.filter((zone, index) => zone !== '' && zones.indexOf(zone) === index)
		.map((zone) => ({ value: zone, label: zone.replaceAll('_', ' ') }));
}

export function offsetOf(timezone: string, now = new Date()): string {
	try {
		return (
			new Intl.DateTimeFormat('en-US', { timeZone: timezone, timeZoneName: 'longOffset' })
				.formatToParts(now)
				.find((part) => part.type === 'timeZoneName')?.value ?? ''
		);
	} catch {
		return '';
	}
}

export function logoProblem(file: Pick<File, 'type' | 'size'>): string {
	if (!(ORGANIZATION_LOGO.types as readonly string[]).includes(file.type)) {
		return 'Choose a PNG or JPEG file.';
	}
	if (file.size > ORGANIZATION_LOGO.maxBytes) {
		return 'The file is larger than 512 KB. Choose a smaller one.';
	}

	return '';
}
