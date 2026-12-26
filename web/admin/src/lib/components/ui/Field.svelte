<script lang="ts">
	import type { IconName } from './icon';
	import type { Snippet } from 'svelte';
	import { Label } from '#lib/components/shadcn/label/index.js';
	import type { FieldControl } from './field';
	import FieldText from './FieldText.svelte';

	type Props = {
		label: string;
		children: Snippet<[FieldControl]>;
		icon?: IconName;
		hint?: string;
		error?: string;
		required?: boolean;
		disabled?: boolean;
		readOnly?: boolean;
		compact?: boolean;
		open?: boolean;
		id?: string;
	};

	let {
		label,
		children,
		icon,
		hint,
		error,
		required,
		disabled,
		readOnly,
		compact = false,
		open = false,
		id
	}: Props = $props();

	const uid = $props.id();
	const controlId = $derived(id ?? `${uid}-control`);
	const noteId = `${uid}-note`;

	const control = $derived<FieldControl>({
		id: controlId,
		'aria-describedby': error || hint ? noteId : undefined,
		'aria-invalid': error !== undefined ? 'true' : undefined,
		required,
		disabled
	});
</script>

<div
	class="field-root"
	data-invalid={error !== undefined || undefined}
	data-disabled={disabled || undefined}
	data-readonly={readOnly || undefined}
>
	<div class="field-box" data-compact={compact || undefined} data-open={open || undefined}>
		<Label for={controlId}><FieldText {label} {icon} {required} /></Label>
		{@render children(control)}
	</div>

	{#if error}
		<p id={noteId} data-part="error-text">
			<i class="ri-error-warning-fill" aria-hidden="true"></i><span>{error}</span>
		</p>
	{:else if hint}
		<p id={noteId} data-part="helper-text">{hint}</p>
	{/if}
</div>
