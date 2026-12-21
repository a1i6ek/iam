/** A page's title: its name, then the company's, as "Sign in · Avtotet"; nothing more, so a
    tab stays short. A missing part is left out, and a name that is the company's shows once. */
export function pageTitle(name: string | null | undefined, company?: string): string {
	return [...new Set([name, company].map((part) => part?.trim()).filter(Boolean))].join(' · ');
}
