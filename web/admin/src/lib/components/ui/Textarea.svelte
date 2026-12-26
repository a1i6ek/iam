<script lang="ts">
	import type { IconName } from './icon';
	import type { HTMLTextareaAttributes } from 'svelte/elements';
	import { Textarea } from '#lib/components/shadcn/textarea/index.js';
	import Field from './Field.svelte';

	type Props = Omit<HTMLTextareaAttributes, 'value'> & {
		label: string;
		value: string;
		icon?: IconName;
		hint?: string;
		error?: string;
		required?: boolean;
		disabled?: boolean;
		rows?: number;
	};

	let {
		label,
		value = $bindable(''),
		icon,
		hint,
		error,
		required,
		disabled,
		rows = 4,
		id,
		...textarea
	}: Props = $props();
</script>

<Field {label} {icon} {hint} {error} {required} {disabled} id={id ?? undefined}>
	{#snippet children(control)}
		<Textarea {...control} {...textarea} bind:value {rows} class="max-h-80" />
	{/snippet}
</Field>
