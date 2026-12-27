<script lang="ts">
	import type { HTMLTextareaAttributes } from 'svelte/elements';
	import type { IconName } from '../lib/icon';
	import FieldBox, { type FieldLook } from './FieldBox.svelte';

	type Props = Omit<HTMLTextareaAttributes, 'value'> & {
		label: string;
		look?: Extract<FieldLook, 'default' | 'none'>;
		value: string;
		icon?: IconName;
		hint?: string;
		error?: string;
	};

	let {
		label,
		look = 'default',
		value = $bindable(''),
		icon,
		hint,
		error,
		rows = 4,
		id,
		...textarea
	}: Props = $props();

	const uid = $props.id();
	const inputId = $derived(id ?? `textarea-${uid}`);
	const noteId = $derived(`${inputId}-note`);
</script>

<FieldBox
	for={inputId}
	{label}
	{look}
	{icon}
	{hint}
	{error}
	{noteId}
	required={Boolean(textarea.required)}
	invalid={Boolean(error)}
	disabled={Boolean(textarea.disabled)}
	readonly={Boolean(textarea.readonly)}
>
	<textarea
		id={inputId}
		data-part="input"
		bind:value
		{rows}
		aria-invalid={error ? 'true' : undefined}
		aria-describedby={error || hint ? noteId : undefined}
		{...textarea}></textarea>
</FieldBox>
