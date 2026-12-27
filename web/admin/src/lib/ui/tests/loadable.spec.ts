import { createRawSnippet } from 'svelte';
import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';
import Loadable from '../components/Loadable.svelte';

const children = createRawSnippet(() => ({ render: () => '<p>Figures</p>' }));
const draw = (loading: boolean) => render(Loadable, { props: { loading, children } }).body;

describe('what is loaded again in place', () => {
	it('keeps its room under the skeleton, out of reach', () => {
		const body = draw(true);
		expect(body).toContain('Figures');
		expect(body).toContain('inert');
		expect(body).toContain('aria-busy="true"');
		expect(body).toContain('skeleton');
	});

	it('is itself alone once loaded', () => {
		const body = draw(false);
		expect(body).toContain('aria-busy="false"');
		expect(body).not.toContain('skeleton');
		expect(body).not.toContain('inert');
	});
});
