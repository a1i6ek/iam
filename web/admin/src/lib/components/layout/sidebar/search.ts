import type { SearchMatch } from '#lib/ui/index.js';
import type { Section, SidebarGroup } from './sections';

export type PageMatch = SearchMatch & { route: Section };

/** How well a page's name matches: from its start, from a word's start, or
 *  anywhere in it, in that order; 0 where it does not. */
function rank(name: string, query: string): number {
	const text = name.toLowerCase();
	if (text.startsWith(query)) return 3;
	if (text.split(/\s+/).some((word) => word.startsWith(query))) return 2;
	return text.includes(query) ? 1 : 0;
}

/** The pages that match, best first; every page where nothing is typed. */
export function searchPages(groups: SidebarGroup[], typed: string): PageMatch[] {
	const query = typed.trim().toLowerCase();

	return groups
		.flatMap((group) =>
			group.items.map((item) => ({
				title: item.label,
				where: group.label,
				icon: item.icon,
				route: item.route,
				// A group's name finds its pages, after those named so themselves.
				rank: query ? rank(item.label, query) || rank(group.label, query) / 10 : 1
			}))
		)
		.filter((match) => match.rank > 0)
		.sort((a, b) => b.rank - a.rank);
}
