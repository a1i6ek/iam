export function pageTitle(name: string | null | undefined, company?: string): string {
	return [...new Set([name, company].map((part) => part?.trim()).filter(Boolean))].join(' · ');
}
