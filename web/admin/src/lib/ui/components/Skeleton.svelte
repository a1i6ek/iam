<script lang="ts">
	type Props = {
		lines?: number;
		height?: string;
		width?: string;
		round?: boolean;
	};

	let { lines = 1, height, width, round = false }: Props = $props();
</script>

{#if height}
	<span class="skeleton" class:round style:height style:width aria-hidden="true"></span>
{:else}
	<span class="lines" style:width aria-hidden="true">
		{#each { length: lines }, index (index)}<span class="skeleton line"></span>{/each}
	</span>
{/if}

<style>
	.skeleton {
		display: block;
		border-radius: var(--radius-xs);
		background: linear-gradient(
				90deg,
				var(--vk-neutral) 25%,
				var(--vk-neutral-hover) 50%,
				var(--vk-neutral) 75%
			)
			0 0 / 300% 100%;
		animation: shimmer 1.5s linear infinite;
	}

	.round {
		border-radius: var(--radius-round);
	}

	.lines {
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
	}

	.line {
		height: 12px;
	}

	.line:last-child:not(:first-child) {
		width: 60%;
	}

	@keyframes shimmer {
		from {
			background-position: 150% 0;
		}

		to {
			background-position: 0 0;
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.skeleton {
			animation: none;
		}
	}
</style>
