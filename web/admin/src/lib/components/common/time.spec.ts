import { render } from 'svelte/server';
import { describe, expect, it, vi } from 'vitest';
import Time from './Time.svelte';

vi.mock('$app/state', () => ({ page: { data: { timeZone: 'Asia/Bishkek' } } }));

describe('a time rendered on the server', () => {
	it.each([
		['the full time, in the zone the page was rendered for', false, '21 Dec 2026, 14:38'],
		['the full time on hover of a relative one', true, 'title="21 Dec 2026, 14:38"']
	])('writes %s', (_case, relative, expected) => {
		const { body } = render(Time, { props: { value: '2026-12-21T08:38:00Z', relative } });
		expect(body).toContain(expected);
	});
});
