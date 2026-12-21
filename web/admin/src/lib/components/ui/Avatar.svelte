<script lang="ts">
	import Thumb from './Thumb.svelte';

	type Props = {
		src?: string;
		size?: 'xs' | 'sm' | 'md';
	};

	let { src, size = 'sm' }: Props = $props();
</script>

<!-- The picture where there is one, else the default every large site shows:
     a head and shoulders in grey, the same for everyone. -->
<Thumb {src} {size} shape="circle">
	{#snippet fallback()}
		<span class="person">
			<svg viewBox="0 0 40 40" fill="currentcolor">
				<circle cx="20" cy="15" r="7.5" />
				<path d="M5 40c0-8.3 6.7-14 15-14s15 5.7 15 14z" />
			</svg>
		</span>
	{/snippet}
</Thumb>

<style>
	.person {
		display: block;
		width: 100%;
		height: 100%;
		background: var(--avatar-fill);
		color: var(--avatar-figure);
	}

	svg {
		display: block;
		width: 100%;
		height: 100%;
	}
</style>
