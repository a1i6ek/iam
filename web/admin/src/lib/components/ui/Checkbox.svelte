<script lang="ts">
	import { Checkbox } from '#lib/components/shadcn/checkbox/index.js';
	import { Label } from '#lib/components/shadcn/label/index.js';

	type Props = {
		checked: boolean | 'indeterminate';
		onChange: (checked: boolean) => void;
		label?: string;
		title?: string;
		disabled?: boolean;
		id?: string;
		name?: string;
	};

	let { checked, onChange, label, title, disabled, id, name }: Props = $props();

	const uid = $props.id();
	const boxId = $derived(id ?? `${uid}-checkbox`);
</script>

<span class="inline-flex items-center gap-2">
	<Checkbox
		id={boxId}
		{name}
		{disabled}
		checked={checked === true}
		indeterminate={checked === 'indeterminate'}
		aria-label={label ? undefined : title}
		onCheckedChange={(value) => onChange(value === true)}
	/>
	{#if label}
		<Label for={boxId} class="font-normal">{label}</Label>
	{/if}
</span>
