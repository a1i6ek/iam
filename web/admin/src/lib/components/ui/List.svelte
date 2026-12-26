<script lang="ts">
	import type { Snippet } from 'svelte';

	type Props = {
		bordered?: boolean;
		label?: string;
		children: Snippet;
	};

	let { bordered = false, label, children }: Props = $props();
</script>

<!-- shadcn's item group: rows split by a rule, framed when bordered. -->
<ul
	class={[
		'm-0 flex w-full list-none flex-col divide-y p-0',
		bordered && 'bg-card overflow-hidden rounded-lg border'
	]}
	aria-label={label}
>
	{@render children()}
</ul>
