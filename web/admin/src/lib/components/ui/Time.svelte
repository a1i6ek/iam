<script lang="ts">
	import { page } from '$app/state';
	import { formatDateTime, formatRelative } from '#lib/utils/format.js';

	type Props = {
		value: string;
		relative?: boolean;
	};

	let { value, relative = false }: Props = $props();

	const timeZone = $derived(page.data.timeZone as string | undefined);
	const full = $derived(formatDateTime(value, timeZone));
</script>

<time datetime={value} title={relative ? full : undefined}>
	{relative ? formatRelative(value, new Date(), timeZone) : full}
</time>

<style>
	time {
		font-variant-numeric: tabular-nums;
		white-space: nowrap;
	}
</style>
