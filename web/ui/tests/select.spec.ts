// @vitest-environment jsdom
import { flushSync, mount, unmount, type ComponentProps } from 'svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import Select from '../components/Select.svelte';

const options = [
	{ value: 'en', label: 'English' },
	{ value: 'ru', label: 'Русский', description: 'Russian' },
	{ value: 'ky', label: 'Кыргызча', description: 'Kyrgyz' }
];

describe('the custom select', () => {
	let cleanup = () => {};
	afterEach(() => cleanup());

	function render(value = 'en', more: Partial<ComponentProps<typeof Select>> = {}) {
		const onchange = vi.fn();
		const target = document.createElement('main');
		document.body.append(target);
		const component = mount(Select, {
			target,
			props: { options, value, label: 'Language', look: 'none' as const, onchange, ...more }
		});
		flushSync();
		cleanup = () => {
			unmount(component);
			target.remove();
		};

		const trigger = target.querySelector<HTMLButtonElement>('[role="combobox"]')!;
		const list = target.querySelector<HTMLUListElement>('[role="listbox"]')!;
		const press = (key: string) => {
			trigger.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true }));
			flushSync();
		};

		return { trigger, list, press, onchange };
	}

	it('shows the chosen option and keeps its list closed', () => {
		const { trigger, list } = render('ru');

		expect(trigger.textContent).toContain('Русский');
		expect(trigger.getAttribute('aria-expanded')).toBe('false');
		expect(list.hidden).toBe(true);
	});

	it('opens on the chosen option, moves with the arrows and chooses with Enter', () => {
		const { trigger, list, press, onchange } = render('en');

		press('ArrowDown');
		expect(list.hidden).toBe(false);
		expect(trigger.getAttribute('aria-activedescendant')).toMatch(/-0$/);

		press('ArrowDown');
		press('ArrowDown');
		press('ArrowDown');
		expect(trigger.getAttribute('aria-activedescendant')).toMatch(/-2$/);

		press('Home');
		press('ArrowDown');
		press('Enter');
		expect(onchange).toHaveBeenCalledExactlyOnceWith('ru');
		expect(list.hidden).toBe(true);
	});

	it('closes on Escape without choosing', () => {
		const { list, press, onchange } = render();

		press('Enter');
		press('End');
		press('Escape');

		expect(list.hidden).toBe(true);
		expect(onchange).not.toHaveBeenCalled();
	});

	it('jumps to the option typed letters start', () => {
		const { press, onchange } = render();

		press('к');

		expect(onchange).toHaveBeenCalledExactlyOnceWith('ky');
	});

	it('chooses an option clicked, and not the one already chosen', () => {
		const { trigger, list, onchange } = render('en');

		trigger.click();
		flushSync();
		list.querySelectorAll('li')[0].click();
		flushSync();
		expect(onchange).not.toHaveBeenCalled();

		trigger.click();
		flushSync();
		list.querySelectorAll('li')[2].click();
		flushSync();
		expect(onchange).toHaveBeenCalledExactlyOnceWith('ky');
	});

	const zones = ['UTC', 'Africa/Abidjan', 'America/New York', 'Asia/Bishkek', 'Asia/New Delhi'];
	const at = (trigger: HTMLElement) =>
		Number(trigger.getAttribute('aria-activedescendant')?.split('-').at(-1));

	it.each([
		['the start of a name', 'af', 1],
		['the start of a word inside one', 'bish', 3],
		['a name with a space in it', 'new d', 4]
	])('finds an option by %s', (_, letters, index) => {
		const { trigger, press } = render('UTC', { options: zones });

		press('Enter');
		for (const letter of letters) press(letter);

		expect(at(trigger)).toBe(index);
	});

	it('opens on Space again right after a typed choice', () => {
		const { list, press } = render('UTC', { options: zones });

		press('Enter');
		press('b');
		press('Enter');
		expect(list.hidden).toBe(true);

		press(' ');
		expect(list.hidden).toBe(false);
	});

	it('moves by a page, and to the very ends', () => {
		const many = Array.from({ length: 30 }, (_, index) => `Option ${index}`);
		const { trigger, press } = render('Option 0', { options: many });

		press('Enter');
		press('PageDown');
		expect(at(trigger)).toBe(8);
		press('End');
		expect(at(trigger)).toBe(29);
		press('PageUp');
		expect(at(trigger)).toBe(21);
	});

	it('closes when the focus goes elsewhere', () => {
		const { trigger, list, press } = render();
		const other = document.createElement('input');
		document.body.append(other);

		trigger.focus();
		press('Enter');
		other.focus();
		flushSync();

		expect(list.hidden).toBe(true);
		expect(document.activeElement).toBe(other);
		other.remove();
	});

	it('opens and closes by its label', () => {
		const { list } = render('en', { look: 'default' });
		const label = document.querySelector('label')!;
		const click = () => {
			label.dispatchEvent(new Event('pointerdown', { bubbles: true }));
			label.click();
			flushSync();
		};

		click();
		expect(list.hidden).toBe(false);
		click();
		expect(list.hidden).toBe(true);
	});

	it('says so while nothing is chosen', () => {
		expect(render('').trigger.textContent).toContain('Choose…');
		cleanup();
		expect(render('', { placeholder: 'Anyone' }).trigger.textContent).toContain('Anyone');
	});
});
