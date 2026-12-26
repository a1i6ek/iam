<script lang="ts">
	import type { HTMLInputAttributes } from 'svelte/elements';
	import { focusOnShow } from '#lib/utils/focus.js';
	import FieldBox, { type FieldLook } from './FieldBox.svelte';

	type Props = Omit<HTMLInputAttributes, 'value'> & {
		label: string;
		look?: FieldLook;
		value: string;
		hint?: string;
		error?: string;
		/** The step's first field: the caret goes in when it shows, and back
		    after the form was sent (focusOnShow), not the browser's attribute. */
		autofocus?: boolean;
	};

	let {
		label,
		look = 'default',
		value = $bindable(''),
		hint,
		error,
		id,
		placeholder,
		autofocus = false,
		...input
	}: Props = $props();

	const uid = $props.id();
	const inputId = $derived(id ?? `field-${uid}`);
	const noteId = $derived(`${inputId}-note`);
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
	{hint}
	{error}
	{noteId}
	invalid={Boolean(error)}
	disabled={Boolean(input.disabled)}
	readonly={Boolean(input.readonly)}
>
	<input
		id={inputId}
		data-part="input"
		bind:value
		aria-invalid={error ? 'true' : undefined}
		aria-describedby={error || hint ? noteId : undefined}
		placeholder={shown}
		{...input}
		{@attach autofocus && focusOnShow(() => !input.disabled)}
	/>
</FieldBox>
