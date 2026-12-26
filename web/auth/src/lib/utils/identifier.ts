export type IdentifierKind = 'email' | 'phone';

export type Accepts = IdentifierKind | 'either';

const NUMBER = /^[\d\s()+.-]+$/;
const ADDRESS = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

export function kindOf(text: string, accepts: Accepts): IdentifierKind | null {
	if (accepts !== 'either') return accepts;

	const trimmed = text.trim();
	if (trimmed === '') return null;
	return NUMBER.test(trimmed) ? 'phone' : 'email';
}

export function looksLikeAddress(text: string): boolean {
	return ADDRESS.test(text.trim());
}
