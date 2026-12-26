<script lang="ts">
	import { Label } from '#lib/components/shadcn/label/index.js';
	import { Switch } from '#lib/components/shadcn/switch/index.js';

	type Props = {
		label: string;
		checked: boolean;
		onChange?: (checked: boolean) => void;
		disabled?: boolean;
		id?: string;
		name?: string;
	};

	let { label, checked = $bindable(false), onChange, disabled, id, name }: Props = $props();

	const uid = $props.id();
	const switchId = $derived(id ?? `${uid}-switch`);
</script>

<span class="inline-flex items-center gap-2">
	<Switch
		id={switchId}
		{name}
		{disabled}
		bind:checked
		onCheckedChange={(value) => onChange?.(value)}
	/>
	<Label for={switchId} class="font-normal">{label}</Label>
</span>
