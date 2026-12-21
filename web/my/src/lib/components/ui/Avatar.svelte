<script lang="ts">
	import { onImageError } from '#lib/utils/image.js';

	type Props = {
		user: { first_name: string; last_name: string; email: string; avatar?: string };
		size?: 'md' | 'lg' | 'xl';
	};

	let { user, size = 'md' }: Props = $props();

	// The picture that could not be shown, so the default stands in for it.
	let failed = $state('');

	const picture = $derived(
		user.avatar && user.avatar !== failed
			? `/api/v1/my/avatar?v=${encodeURIComponent(user.avatar)}`
			: ''
	);
</script>

<!-- The person's picture where they have one, else the default every large
     site shows: a head and shoulders in grey, the same for everyone, so no
     colour or letter seems to say something about them. -->
<span class={['avatar', size]} class:unset={!picture} aria-hidden="true">
	{#if picture}
		<img src={picture} alt="" {@attach onImageError(() => (failed = user.avatar ?? ''))} />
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

	.md {
		width: 32px;
		height: 32px;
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
