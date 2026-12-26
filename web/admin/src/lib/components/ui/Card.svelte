<script lang="ts">
	import type { Snippet } from 'svelte';
	import * as Shadcn from '#lib/components/shadcn/card/index.js';

	type Props = {
		padded?: boolean;
		children: Snippet;
	};

	let { padded = false, children }: Props = $props();
</script>

<Shadcn.Root class={padded ? 'block px-4' : 'block gap-0 py-0'}>
	{@render children()}
</Shadcn.Root>
