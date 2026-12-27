<script lang="ts">
	import type { HTMLInputAttributes } from 'svelte/elements';
	import { focusOnShow } from '../lib/focus';
	import type { IconName } from '../lib/icon';
	import CopyButton from './CopyButton.svelte';
	import FieldBox, { type FieldLook } from './FieldBox.svelte';
	import Spinner from './Spinner.svelte';

	type Props = Omit<HTMLInputAttributes, 'value' | 'size'> & {
		label: string;
		look?: FieldLook;
		value: string;
		icon?: IconName;
		hint?: string;
		error?: string;
		/** After the value, such as a unit: "minutes". */
		suffix?: string;
		copyable?: boolean;
		loading?: boolean;
		/** The step's first field: the caret goes in when it shows, and back
		    after the form was sent (focusOnShow), not the browser's attribute. */
		autofocus?: boolean;
	};

	let {
		label,
		look = 'default',
		value = $bindable(''),
		icon,
		hint,
		error,
		suffix,
		copyable = false,
		loading = false,
		id,
		placeholder,
		autofocus = false,
		...input
	}: Props = $props();

	const uid = $props.id();
	const inputId = $derived(id ?? `field-${uid}`);
	const noteId = $derived(`${inputId}-note`);
	const adorned = $derived(Boolean(suffix) || copyable || loading);
	const shown = $derived(
		look === 'none'
			? (placeholder ?? label)
			: look === 'floating'
				? (placeholder ?? ' ')
				: placeholder
	);
</script>

<FieldBox
	for={inputId}
	{label}
	{look}
	{icon}
	{hint}
	{error}
	{noteId}
	required={Boolean(input.required)}
	invalid={Boolean(error)}
	disabled={Boolean(input.disabled)}
	readonly={Boolean(input.readonly)}
	end={adorned ? adornment : undefined}
>
	<input
		id={inputId}
		data-part="input"
		bind:value
		aria-invalid={error ? 'true' : undefined}
		aria-describedby={error || hint ? noteId : undefined}
		aria-busy={loading || undefined}
		placeholder={shown}
		{...input}
		{@attach autofocus && focusOnShow(() => !input.disabled)}
	/>
</FieldBox>

{#snippet adornment()}
	<span class="field-end" data-wide={suffix ? '' : undefined}>
		{#if suffix}<span class="suffix">{suffix}</span>{/if}
		{#if loading}
			<Spinner />
		{:else if copyable}
			<CopyButton value={String(value)} {label} />
		{/if}
	</span>
{/snippet}

<style>
	.suffix {
		padding: 0 var(--space-2);
		pointer-events: none;
	}
</style>
