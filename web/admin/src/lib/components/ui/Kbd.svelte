<script lang="ts">
	import type { Snippet } from 'svelte';
	import { Kbd } from '#lib/components/shadcn/kbd/index.js';

	type Props = {
		children: Snippet;
	};

	let { children }: Props = $props();
</script>

<Kbd>{@render children()}</Kbd>
