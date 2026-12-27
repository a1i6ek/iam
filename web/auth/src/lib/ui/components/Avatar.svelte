<script lang="ts">
	import { onImageError } from '../lib/image';

	type Props = {
		/** The person's picture; the default person where there is none, or it
		    cannot load. */
		src?: string;
		size?: 'xs' | 'sm' | 'md' | 'lg' | 'xl';
	};

	let { src, size = 'sm' }: Props = $props();

	let failed = $state('');

	const picture = $derived(src && src !== failed ? src : '');
</script>

<span class={['avatar', size]} class:unset={!picture} aria-hidden="true">
	{#if picture}
		<img src={picture} alt="" {@attach onImageError(() => (failed = picture))} />
	{:else}
		<svg viewBox="0 0 40 40" fill="currentcolor">
			<circle cx="20" cy="15" r="7.5" />
			<path d="M5 40c0-8.3 6.7-14 15-14s15 5.7 15 14z" />
		</svg>
	{/if}
</span>

<style>
	.avatar {
		display: grid;
		place-items: center;
		flex-shrink: 0;
		overflow: hidden;
		border-radius: 50%;
	}

	.unset {
		background: var(--vk-avatar-fill);
		color: var(--vk-avatar-figure);
	}

	img,
	svg {
		width: 100%;
		height: 100%;
		object-fit: cover;
	}

	.xs {
		width: 24px;
		height: 24px;
	}

	.sm {
		width: 32px;
		height: 32px;
	}

	.md {
		width: 40px;
		height: 40px;
	}

	.lg {
		width: 48px;
		height: 48px;
	}

	.xl {
		width: 56px;
		height: 56px;
	}
</style>
