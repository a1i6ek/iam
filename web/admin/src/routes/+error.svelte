<script lang="ts">
	import { page } from '$app/state';
	import ErrorMessage from '#lib/components/layout/ErrorMessage.svelte';

	import ThemeToggle from '#lib/components/layout/ThemeToggle.svelte';
</script>

<main>
	<div class="corner"><ThemeToggle /></div>

	<ErrorMessage status={page.status} message={page.error?.message} />
</main>

<style>
	main {
		display: grid;
		min-height: 100dvh;
		padding: var(--space-5);
	}

	.corner {
		position: fixed;
		top: var(--space-3);
		right: var(--space-3);
		color: var(--color-text-hint);
	}
</style>
