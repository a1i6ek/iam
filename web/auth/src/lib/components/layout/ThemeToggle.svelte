<script lang="ts">
	import { onMount } from 'svelte';
	import { useTranslator } from '#lib/i18n/index.js';
	import { currentTheme, switchTheme, type Theme } from '#lib/theme.js';

	const t = useTranslator();

	let button = $state<HTMLButtonElement>();
	let drawn = $state<Theme>('light');
	let switching = $state(false);

	onMount(() => {
		drawn = currentTheme();

		const system = matchMedia('(prefers-color-scheme: dark)');
		const follow = () => (drawn = currentTheme());
		system.addEventListener('change', follow);
		return () => system.removeEventListener('change', follow);
	});

	async function toggle() {
		if (switching) return;

		switching = true;
		const next: Theme = currentTheme() === 'dark' ? 'light' : 'dark';
		try {
			await switchTheme(next, button);
		} finally {
			drawn = currentTheme();
			switching = false;
		}
	}
</script>

<button
	bind:this={button}
	type="button"
	class="toggle"
	data-theme-drawn={drawn}
	aria-label={drawn === 'dark' ? t('theme.to_light') : t('theme.to_dark')}
	onclick={toggle}
>
	<i class="ri-sun-line sun" aria-hidden="true"></i>
	<i class="ri-moon-line moon" aria-hidden="true"></i>
</button>

<style>
	.toggle {
		position: relative;
		display: grid;
		place-items: center;
		width: var(--control-height);
		height: var(--control-height);
		margin: 0;
		padding: 0;
		border: 0;
		border-radius: var(--radius-control);
		background: transparent;
		color: var(--vk-icon-secondary);
		cursor: pointer;
		transition:
			background-color var(--speed),
			color var(--speed);
	}

	.toggle:hover {
		background: var(--vk-hover);
		color: var(--color-text);
	}

	.toggle:focus-visible {
		outline: 2px solid var(--color-focus);
		outline-offset: 1px;
	}

	.sun,
	.moon {
		position: absolute;
		display: flex;
		font-size: var(--field-icon);
		transition:
			opacity 300ms ease,
			transform 300ms ease;
	}

	.toggle[data-theme-drawn='light'] .sun,
	.toggle[data-theme-drawn='dark'] .moon {
		opacity: 0;
		transform: rotate(-90deg) scale(0.5);
	}

	@media (prefers-reduced-motion: reduce) {
		.sun,
		.moon {
			transition: none;
		}
	}
</style>
