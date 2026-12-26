<script lang="ts">
	import { onImageError } from '#lib/utils/image.js';
	type Props = {
		src?: string;
		name: string;
		size?: 'sm' | 'md';
	};

	let { src, name, size = 'sm' }: Props = $props();

	let failed = $state('');

	const picture = $derived(src && src !== failed ? src : '');

	const initial = $derived(Array.from(name.trim())[0]?.toLocaleUpperCase() ?? '');
</script>

<span class="logo {size}" class:picture aria-hidden="true">
	{#if picture}
		<img src={picture} alt="" {@attach onImageError(() => (failed = picture))} />
	{:else}
		{initial}
	{/if}
</span>

<style>
	.logo {
		display: inline-flex;
		flex-shrink: 0;
		align-items: center;
		justify-content: center;
		overflow: hidden;
		aspect-ratio: 1;
		border-radius: var(--radius-lg);
		background: var(--color-accent);
		color: var(--color-accent-text);
		user-select: none;
		font-family: var(--font-family-sans);
		font-weight: var(--font-weight-semibold);
		line-height: 1;
		letter-spacing: -0.02em;
		font-variant-numeric: lining-nums;
		-webkit-font-smoothing: antialiased;
	}

	.sm {
		width: 34px;
		font-size: var(--font-size-xl);
	}

	.md {
		width: var(--control-height);
		font-size: var(--font-size-lg);
	}

	.picture {
		background: transparent;
		color: inherit;
	}

	img {
		width: 100%;
		height: 100%;
		object-fit: contain;
	}
</style>
