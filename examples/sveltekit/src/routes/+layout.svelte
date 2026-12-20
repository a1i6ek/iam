<script lang="ts">
	import { resolve } from '$app/paths';
	import favicon from '#lib/assets/favicon.svg';
	import type { LayoutProps } from './$types';

	let { data, children }: LayoutProps = $props();
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
	<title>IAM · SvelteKit example</title>
</svelte:head>

<header>
	<strong>SvelteKit example</strong>
	{#if data.user}
		<nav>
			<a href={resolve('/')}>Profile</a>
			<a href={resolve('/notes')}>Notes</a>
			<a href={resolve('/account')}>Account</a>
		</nav>
		<form method="POST" action="/auth/logout">
			<button>Sign out</button>
		</form>
	{/if}
</header>

<main>
	{@render children()}
</main>

<style>
	:global(body) {
		margin: 0;
		font-family: system-ui, sans-serif;
		line-height: 1.5;
		color: #1f2328;
		background: #f6f8fa;
	}
	header {
		display: flex;
		gap: 1.5rem;
		align-items: center;
		padding: 0.75rem 1.5rem;
		background: #fff;
		border-bottom: 1px solid #d0d7de;
	}
	nav {
		display: flex;
		gap: 1rem;
		flex: 1;
	}
	main {
		max-width: 48rem;
		margin: 2rem auto;
		padding: 0 1.5rem;
	}
	:global(section) {
		background: #fff;
		border: 1px solid #d0d7de;
		border-radius: 8px;
		padding: 1rem 1.25rem;
		margin-bottom: 1rem;
	}
	:global(pre) {
		overflow-x: auto;
		background: #f6f8fa;
		padding: 0.75rem;
		border-radius: 6px;
	}
	:global(.error) {
		color: #cf222e;
	}
</style>
