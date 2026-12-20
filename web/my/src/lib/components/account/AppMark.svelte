<script lang="ts">
	import { onImageError } from '#lib/utils/image.js';
	import { BRAND } from '#lib/brand.js';
	import { useTranslator } from '#lib/i18n/index.js';

	type Props = {
		name?: string;
		logo?: string;
		size?: number;
	};

	let { name = '', logo = '', size = 56 }: Props = $props();

	const t = useTranslator();

	let failed = $state(false);

	const initial = $derived(name.trim().charAt(0).toUpperCase());
</script>

{#if logo && !failed}
	<img
		class="mark"
		src={logo}
		alt={t('shell.logo', { name })}
		style="

--size: {size}px"
		{@attach onImageError(() => (failed = true))}
	/>
{:else}
	<span
		class="mark initial"
		style="

--size: {size}px"
		aria-hidden="true"
	>
		{#if initial}{initial}{:else}<i
				class={BRAND.icon}
				style:font-size="{size * 0.45}px"
				aria-hidden="true"
			></i>{/if}
	</span>
{/if}

<style>
	.mark {
		display: grid;
		place-items: center;
		flex-shrink: 0;
		width: var(--size);
		height: var(--size);
		border: var(--vk-border-width) solid var(--color-border);
		border-radius: calc(var(--size) * 0.25);
		background: var(--color-surface);
		object-fit: contain;
	}

	.initial {
		border: 0;

		/* The brand's blue with a white letter on either theme, as the logo's mark. */
		background: var(--logo-mark);
		color: var(--logo-mark-letter);
		font-size: calc(var(--size) * 0.42);
		font-weight: var(--font-weight-semibold);
	}
</style>
