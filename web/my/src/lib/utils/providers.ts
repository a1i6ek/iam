/** The mark of each kind of social provider, as the sign-in page shows it. */
const marks: Record<string, string> = {
	google: 'ri-google-fill',
	apple: 'ri-apple-fill',
	yandex: 'ri-key-2-line',
	vk: 'ri-vk-fill',
	telegram: 'ri-telegram-fill',
	oidc: 'ri-shield-keyhole-line'
};

export function providerMark(kind: string): string {
	return marks[kind] ?? 'ri-key-2-line';
}
