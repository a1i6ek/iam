import axe from 'axe-core';
import { mount, unmount, type Component } from 'svelte';
import { expect } from 'vitest';

window.matchMedia ??= (query: string) =>
	({
		matches: false,
		media: query,
		onchange: null,
		addEventListener: () => {},
		removeEventListener: () => {},
		dispatchEvent: () => false
	}) as unknown as MediaQueryList;

let lastScan: Promise<unknown> = Promise.resolve();

function scan(target: HTMLElement): Promise<axe.AxeResults> {
	const run = lastScan.then(() =>
		axe.run(target, { rules: { 'color-contrast': { enabled: false } } })
	);
	lastScan = run.catch(() => {});
	return run;
}

export async function expectAccessible<Props extends Record<string, unknown>>(
	component: Component<Props>,
	props: Props,
	{ page = false }: { page?: boolean } = {}
): Promise<void> {
	const target = document.createElement(page ? 'div' : 'main');
	document.body.append(target);
	const mounted = mount(component, { target, props });

	try {
		const { violations } = await scan(target);
		const found = violations.map(
			(violation) =>
				`${violation.id}: ${violation.help} (${violation.nodes.map((node) => node.html).join(', ')})`
		);
		expect(found, `axe found:\n${found.join('\n')}`).toEqual([]);
	} finally {
		await unmount(mounted);
		target.remove();
	}
}
