<script lang="ts">
	import { Label } from '#lib/components/shadcn/label/index.js';
	import { Switch } from '#lib/components/shadcn/switch/index.js';

	type Props = {
		label: string;
		description?: string;
		checked: boolean;
		disabled?: boolean;
		id?: string;
		name?: string;
		onChange?: (checked: boolean) => void;
	};

	let {
		label,
		description,
		checked = $bindable(false),
		disabled,
		id,
		name,
		onChange
	}: Props = $props();

	const uid = $props.id();
	const switchId = $derived(id ?? `${uid}-switch`);
	const descriptionId = `${uid}-description`;
</script>

<div class="switch-field flex items-center justify-between gap-4 py-3">
	<span class="flex min-w-0 flex-col gap-0.5">
		<Label for={switchId}>{label}</Label>
		{#if description}
			<span id={descriptionId} class="text-muted-foreground text-sm">{description}</span>
		{/if}
	</span>
	<Switch
		id={switchId}
		{name}
		{disabled}
		bind:checked
		aria-describedby={description ? descriptionId : undefined}
		onCheckedChange={(value) => onChange?.(value)}
	/>
</div>

<style>
	:global(.switch-field + .switch-field) {
		border-top: 1px solid var(--color-border);
	}
</style>
