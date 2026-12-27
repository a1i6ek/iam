<script module lang="ts">
	export type Crumb = { label: string; href: string };
</script>

<script lang="ts">
	let { trail }: { trail: Crumb[] } = $props();
</script>

<nav aria-label="Breadcrumb">
	<ol>
		{#each trail as crumb (crumb.href)}
			<li>
				<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- the caller resolves it -->
				<a href={crumb.href}>{crumb.label}</a>
				<i class="ri-arrow-right-s-line" aria-hidden="true"></i>
			</li>
		{/each}
	</ol>
</nav>

<style>
	ol {
		display: flex;
		flex-wrap: wrap;
		margin: 0;
		padding: 0;
		list-style: none;
	}

	li {
		display: flex;
		align-items: center;
		color: var(--color-text-hint);
		font: var(--font-body-sm);
	}

	a {
		color: inherit;
		text-decoration: none;
	}

	a:hover {
		color: var(--color-link);
	}
</style>
