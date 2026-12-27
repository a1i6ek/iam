<script lang="ts">
	import { focusOnShow } from '../lib/focus';
	import { useLabels } from '../lib/labels';
	import FieldBox, { type FieldLook } from './FieldBox.svelte';

	type Props = {
		label: string;
		look?: FieldLook;
		value: string;
		autocomplete?: 'current-password' | 'new-password';
		name?: string;
		required?: boolean;
		disabled?: boolean;
		hint?: string;
		error?: string;
		aside?: { label: string; href: string };
		/** Another element that describes the field, such as the rules a new
		    password has to meet. */
		describedBy?: string;
		autofocus?: boolean;
	};

	let {
		label,
		look = 'default',
		value = $bindable(''),
		autocomplete = 'current-password',
		name,
		required = false,
		disabled = false,
		hint,
		error,
		aside,
		describedBy,
		autofocus = false
	}: Props = $props();

	const labels = useLabels();

	let visible = $state(false);

	const uid = $props.id();
	const inputId = `password-${uid}`;
	const noteId = `${inputId}-note`;
	const described = $derived(
		[error || hint ? noteId : '', describedBy ?? ''].filter(Boolean).join(' ') || undefined
	);
</script>

<FieldBox
	for={inputId}
	{label}
	{look}
	{hint}
	{error}
	{noteId}
	after={aside ? forgot : undefined}
	{required}
	invalid={Boolean(error)}
	{disabled}
>
	<input
		id={inputId}
		data-part="input"
		type={visible ? 'text' : 'password'}
		bind:value
		{name}
		{required}
		{autocomplete}
		{disabled}
		autocapitalize="none"
		spellcheck="false"
		placeholder={look === 'none' ? label : look === 'floating' ? ' ' : undefined}
		aria-invalid={error ? 'true' : undefined}
		aria-describedby={described}
		{@attach autofocus && focusOnShow(() => !disabled)}
	/>
	{#snippet end()}
		<button
			type="button"
			data-part="visibility-trigger"
			onclick={() => (visible = !visible)}
			aria-label={visible ? labels.hidePassword : labels.showPassword}
			aria-pressed={visible}
			{disabled}
		>
			<i class={visible ? 'ri-eye-off-line' : 'ri-eye-line'} aria-hidden="true"></i>
		</button>
	{/snippet}
</FieldBox>

{#snippet forgot()}
	{#if aside}
		<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- built with resolve() by the page -->
		<a href={aside.href}>{aside.label}</a>
	{/if}
{/snippet}
