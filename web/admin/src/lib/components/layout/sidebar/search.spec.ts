import { describe, expect, it } from 'vitest';
import { searchPages } from './search';
import type { SidebarGroup } from './sections';

const groups: SidebarGroup[] = [
	{
		id: 'users',
		label: 'User management',
		items: [
			{ route: '/(panel)/users', label: 'Users', icon: 'ri-group-line' },
			{ route: '/(panel)/admin-roles', label: 'Admin roles', icon: 'ri-admin-line' },
			{ route: '/(panel)/roles', label: 'Roles', icon: 'ri-shield-user-line' }
		]
	}
];

describe('searching the pages', () => {
	it.each([
		['nothing typed gives them all', '', ['Users', 'Admin roles', 'Roles']],
		['a name’s start comes before a later word', 'ROL', ['Roles', 'Admin roles']],
		['a part of a word is found', 'ser', ['Users', 'Admin roles', 'Roles']],
		['a group’s name finds its pages', 'manage', ['Users', 'Admin roles', 'Roles']],
		['nothing matches', 'zebra', []]
	])('%s', (_case, query, titles) => {
		expect(searchPages(groups, query).map((match) => match.title)).toEqual(titles);
	});
});
