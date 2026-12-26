<script lang="ts">
	import { Input } from '#lib/components/shadcn/input/index.js';
	import Field from './Field.svelte';

	type Props = {
		label: string;
		value: string;
		disabled?: boolean;
		required?: boolean;
		name?: string;
		autocomplete?: 'current-password' | 'new-password';
		hint?: string;
	};

	let {
		label,
		value = $bindable(''),
		disabled,
		required,
		name,
		autocomplete = 'current-password',
		hint
	}: Props = $props();

	let visible = $state(false);
</script>

<Field {label} {hint} {required} {disabled}>
	{#snippet children(control)}
		<div class="relative">
			<Input
				{...control}
				{name}
				type={visible ? 'text' : 'password'}
				bind:value
				{autocomplete}
				class="pr-10"
			/>
			<button
				type="button"
				class="text-muted-foreground hover:text-foreground focus-visible:ring-ring/50 absolute top-1/2 right-1 flex size-7 -translate-y-1/2 items-center justify-center rounded-full outline-none focus-visible:ring-3 disabled:opacity-50"
				aria-label={visible ? 'Hide password' : 'Show password'}
				aria-pressed={visible}
				{disabled}
				onclick={() => (visible = !visible)}
			>
				<i
					class={visible ? 'ri-eye-off-line' : 'ri-eye-line'}
					style:font-size="17px"
					aria-hidden="true"
				></i>
			</button>
		</div>
	{/snippet}
</Field>
