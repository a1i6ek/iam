<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { IconName } from '../lib/icon';
	import { onImageError } from '../lib/image';

	type Props = {
		src?: string;
		icon?: IconName;
		/** Its first letter, where there is no picture. */
		name?: string;
		size?: 'xs' | 'sm' | 'md' | 'lg';
		shape?: 'square' | 'circle';
		tone?: 'neutral' | 'accent';
		/** The picture alone, with no tile behind it. */
		bare?: boolean;
		fallback?: Snippet;
	};

	let {
		src,
		icon,
		name = '',
		size = 'md',
		shape = 'square',
		tone = 'neutral',
		bare = false,
		fallback
	}: Props = $props();

	let failed = $state('');

	const picture = $derived(src && src !== failed ? src : '');
	const initial = $derived(Array.from(name.trim())[0]?.toLocaleUpperCase() ?? '');
</script>

<span class={['thumb', size, shape, tone, { bare: bare && picture }]} aria-hidden="true">
	{#if picture}
		<img src={picture} alt="" {@attach onImageError(() => (failed = picture))} />
	{:else if fallback}
		{@render fallback()}
	{:else if icon}
		<i class={icon}></i>
	{:else}
		{initial}
	{/if}
</span>

<style>
	.thumb {
		display: inline-grid;
		flex: none;
		place-items: center;
		overflow: hidden;
		width: 40px;
		height: 40px;
		border-radius: var(--radius-lg);
		background: var(--fill-thumb);
		color: var(--color-text-hint);
		font: var(--font-heading-sm);
		user-select: none;
	}

	.xs {
		width: 28px;
		height: 28px;
		border-radius: var(--radius-sm);
	}

	.sm {
		width: 32px;
		height: 32px;
		border-radius: var(--radius-md);
	}

	.lg {
		width: 48px;
		height: 48px;
		border-radius: var(--radius-xl);
		font: var(--font-heading-lg);
	}

	.lg i {
		font-size: var(--icon-xl);
	}

	.circle {
		border-radius: var(--radius-round);
	}

	.accent {
		background: var(--vk-info-soft);
		color: var(--vk-info-text);
	}

	.bare {
		border-radius: 0;
		background: none;
	}

	.bare.circle {
		border-radius: var(--radius-round);
	}

	img {
		width: 100%;
		height: 100%;
		object-fit: contain;
	}
</style>
