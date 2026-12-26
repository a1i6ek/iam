<script lang="ts">
	import type { IconName } from './icon';
	import type { HTMLInputAttributes, HTMLInputTypeAttribute } from 'svelte/elements';
	import { Input } from '#lib/components/shadcn/input/index.js';
	import CopyButton from './CopyButton.svelte';
	import Field from './Field.svelte';
	import Spinner from './Spinner.svelte';

	type Props = Omit<HTMLInputAttributes, 'value' | 'size' | 'type' | 'files'> & {
		label: string;
		value: string;
		type?: Exclude<HTMLInputTypeAttribute, 'file'>;
		icon?: IconName;
		hint?: string;
		error?: string;
		required?: boolean;
		disabled?: boolean;
		readOnly?: boolean;
		copyable?: boolean;
		suffix?: string;
		compact?: boolean;
		loading?: boolean;
	};

	let {
		label,
		value = $bindable(''),
		icon,
		hint,
		error,
		required,
		disabled,
		readOnly,
		copyable = false,
		suffix,
		compact = false,
		loading = false,
		id,
		class: className,
		...input
	}: Props = $props();

	const adorned = $derived(copyable || suffix !== undefined || loading);
</script>

<Field
	{label}
	{icon}
	{hint}
	{error}
	{required}
	{disabled}
	{readOnly}
	{compact}
	id={id ?? undefined}
>
	{#snippet children(control)}
		<div class="relative">
			<Input
				{...control}
				{...input}
				bind:value
				readonly={readOnly}
				aria-busy={loading || undefined}
				class={[
					adorned && (copyable || loading) && 'pr-10',
					suffix !== undefined && (copyable || loading ? 'pr-28' : 'pr-20'),
					className
				]}
			/>
			{#if suffix}
				<span
					class={[
						'text-muted-foreground pointer-events-none absolute top-1/2 -translate-y-1/2 text-sm',
						copyable || loading ? 'right-11' : 'right-3'
					]}>{suffix}</span
				>
			{/if}
			{#if loading}
				<span
					class="text-muted-foreground pointer-events-none absolute top-1/2 right-2 flex size-7 -translate-y-1/2 items-center justify-center"
					><Spinner /></span
				>
			{:else if copyable}
				<span class="absolute top-1/2 right-1 -translate-y-1/2"><CopyButton {value} {label} /></span
				>
			{/if}
		</div>
	{/snippet}
</Field>
