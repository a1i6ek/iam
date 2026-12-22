<script lang="ts">
	import { Checkbox } from '@ark-ui/svelte/checkbox';
	import Flag from './Flag.svelte';

	type Props = {
		checked: boolean | 'indeterminate';
		onChange: (checked: boolean) => void;
		label?: string;
		/** A country's code: its flag before the label. */
		flag?: string;
		title?: string;
		disabled?: boolean;
		id?: string;
		name?: string;
	};

	let { checked, onChange, label, flag, title, disabled, id, name }: Props = $props();
</script>

<Checkbox.Root
	{id}
	{name}
	{checked}
	{disabled}
	onCheckedChange={(details) => onChange(details.checked === true)}
>
	<Checkbox.Control>
		<Checkbox.Indicator>
			<i class="ri-check-line" style:font-size="14px" aria-hidden="true"></i>
		</Checkbox.Indicator>
		<Checkbox.Indicator indeterminate>
			<i class="ri-subtract-line" style:font-size="14px" aria-hidden="true"></i>
		</Checkbox.Indicator>
	</Checkbox.Control>

	{#if label}
		<Checkbox.Label
			>{#if flag}<span class="flagged"><Flag code={flag} />{label}</span
				>{:else}{label}{/if}</Checkbox.Label
		>
	{/if}

	<Checkbox.HiddenInput aria-label={label ?? title} />
</Checkbox.Root>

<style>
	.flagged {
		display: inline-flex;
		align-items: center;
		gap: var(--space-2);
	}
</style>
