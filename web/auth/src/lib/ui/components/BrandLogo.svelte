<script lang="ts">
	import { LOGO } from '../lib/logo';

	/** The company's logo. Change it with `make brand logo=…`. */
	type Props = {
		height?: number;
		label?: string;
	};

	let { height = 26, label }: Props = $props();

	const width = $derived(Math.round((height * LOGO.width) / LOGO.height));
</script>

<svg
	class="logo"
	{width}
	{height}
	viewBox={LOGO.viewBox}
	role={label ? 'img' : undefined}
	aria-label={label}
	aria-hidden={label ? undefined : 'true'}
	focusable="false"
	xmlns="http://www.w3.org/2000/svg"
>
	{#each LOGO.paths as { part, evenodd, d }, index (index)}
		<path class={part} fill-rule={evenodd ? 'evenodd' : undefined} {d} />
	{/each}
</svg>

<style>
	.logo {
		display: block;
		flex: none;
		color: var(--color-text);
		fill: currentcolor;
	}

	.mark {
		fill: var(--logo-mark);
	}

	.letter {
		fill: var(--logo-mark-letter);
	}
</style>
