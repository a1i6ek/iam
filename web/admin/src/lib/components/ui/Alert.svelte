<script lang="ts">
	import type { Snippet } from 'svelte';
	import * as Shadcn from '#lib/components/shadcn/alert/index.js';

	type Props = {
		tone?: 'danger' | 'warning' | 'info' | 'success';
		children: Snippet;
	};

	let { tone = 'danger', children }: Props = $props();

	const icons = {
		danger: 'ri-error-warning-line',
		warning: 'ri-alert-line',
		info: 'ri-information-line',
		success: 'ri-checkbox-circle-line'
	};

	const tones = {
		danger: '',
		warning: 'text-(--color-warning)',
		info: 'text-(--color-info)',
		success: 'text-(--color-success)'
	};
</script>

<Shadcn.Root
	variant={tone === 'danger' ? 'destructive' : 'default'}
	class="grid-cols-[auto_1fr] gap-x-2.5 px-3 py-2.5"
	role={tone === 'danger' ? 'alert' : 'status'}
>
	<i class="{icons[tone]} {tones[tone]} row-span-2 text-base leading-5" aria-hidden="true"></i>
	<Shadcn.Description
		class="text-foreground min-w-0 text-sm [overflow-wrap:anywhere] {tone === 'danger'
			? 'text-destructive'
			: ''}">{@render children()}</Shadcn.Description
	>
</Shadcn.Root>
