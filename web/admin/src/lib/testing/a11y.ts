import axe from 'axe-core';
import { mount, tick, unmount, type Component } from 'svelte';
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

globalThis.ResizeObserver ??= class {
	observe() {}
	unobserve() {}
	disconnect() {}
};

// jsdom draws no dialog: one that is open is, here, only marked so.
HTMLDialogElement.prototype.showModal ??= function (this: HTMLDialogElement) {
	this.open = true;
};
HTMLDialogElement.prototype.close ??= function (this: HTMLDialogElement) {
	this.open = false;
};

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

const controls =
	'input:not([type="hidden"]):not([aria-hidden="true"]), textarea, select:not([aria-hidden="true"]), [role="combobox"], [role="switch"]';

export async function expectDescribed<Props extends Record<string, unknown>>(
	component: Component<Props>,
	props: Props,
	text: string
): Promise<void> {
	const target = document.createElement('main');
	document.body.append(target);
	const mounted = mount(component, { target, props });
	await tick();
	await new Promise((settled) => setTimeout(settled, 0));

	try {
		const found = [...target.querySelectorAll<HTMLElement>(controls)];
		expect(found.length, 'no control to describe').toBeGreaterThan(0);
		for (const control of found) {
			const description = (control.getAttribute('aria-describedby') ?? '')
				.split(/\s+/)
				.filter(Boolean)
				.map((id) => document.getElementById(id)?.textContent?.trim() ?? '')
				.join(' ');
			expect(description, `${control.outerHTML.slice(0, 120)} is not described`).toContain(text);
		}
	} finally {
		await unmount(mounted);
		target.remove();
	}
}

export async function expectAccessibleWithQueries<Props extends Record<string, unknown>>(
	component: Component<Props>,
	props: Props
): Promise<void> {
	const { default: WithQueryClient } = await import('./WithQueryClient.svelte');
	return expectAccessible(WithQueryClient, {
		component: component as unknown as Component<Record<string, unknown>>,
		props
	});
}
