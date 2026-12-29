import { createContext } from 'svelte';
import { SvelteSet } from 'svelte/reactivity';
import { rememberClosedGroups, rememberSidebar, type SidebarState } from './sidebar';

export type Shell = {
	readonly collapsed: boolean;
	toggle: () => void;
	/** The menu as a panel over the page, on a narrow screen. */
	panelOpen: boolean;
	searchOpen: boolean;

	isOpen: (id: string) => boolean;
	toggleGroup: (id: string) => void;
};

const [getShell, setShell, hasShell] = createContext<Shell>();

export function provideShell(initial: SidebarState, closedGroups: string[]): Shell {
	let collapsed = $state(initial === 'mini');
	let panelOpen = $state(false);
	let searchOpen = $state(false);

	// The closed ones are held, not the open ones, so a section a release adds
	// arrives open rather than hidden from whoever had folded the others.
	const closed = new SvelteSet(closedGroups);

	const shell: Shell = {
		get collapsed() {
			return collapsed;
		},

		get panelOpen() {
			return panelOpen;
		},
		set panelOpen(open: boolean) {
			panelOpen = open;
		},

		get searchOpen() {
			return searchOpen;
		},
		set searchOpen(open: boolean) {
			searchOpen = open;
		},

		toggle() {
			collapsed = !collapsed;
			rememberSidebar(collapsed ? 'mini' : 'wide');
		},

		isOpen(id: string) {
			return !closed.has(id);
		},

		toggleGroup(id: string) {
			if (closed.has(id)) {
				closed.delete(id);
			} else {
				closed.add(id);
			}

			rememberClosedGroups([...closed]);
		}
	};

	return setShell(shell);
}

export function useShell(): Shell {
	if (!hasShell()) throw new Error('useShell() needs the panel layout above it');

	return getShell();
}
