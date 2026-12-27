<script lang="ts">
	import { onMount } from 'svelte';
	import { useLabels } from '../lib/labels';
	import IconButton from './IconButton.svelte';
	import { currentTheme, switchTheme, type Theme } from '../lib/theme';

	/** Keeps the choice, in the app's own cookie. */
	let { onchoose }: { onchoose: (theme: Theme) => void } = $props();

	const labels = useLabels();

	let drawn = $state<Theme>('light');
	let switching = $state(false);

	onMount(() => {
		drawn = currentTheme();

		const system = matchMedia('(prefers-color-scheme: dark)');
		const follow = () => (drawn = currentTheme());
		system.addEventListener('change', follow);
		return () => system.removeEventListener('change', follow);
	});

	async function toggle(event: MouseEvent & { currentTarget: HTMLElement }) {
		// The change spreads from the button.
		const button = event.currentTarget;
		if (switching) return;

		switching = true;
		const next: Theme = currentTheme() === 'dark' ? 'light' : 'dark';
		try {
			await switchTheme(next, onchoose, button);
		} finally {
			drawn = currentTheme();
			switching = false;
		}
	}
</script>

<IconButton
	icon={drawn === 'dark' ? 'ri-sun-line' : 'ri-moon-line'}
	label={drawn === 'dark' ? labels.toLight : labels.toDark}
	onclick={toggle}
/>
