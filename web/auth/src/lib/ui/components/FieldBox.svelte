<script module lang="ts">
	/** default: the label over the box. none: said to screen readers only.
	    floating: inside the box, rising as it fills. inline: before the value,
	    for a filter in a toolbar. */
	export type FieldLook = 'default' | 'none' | 'floating' | 'inline';
</script>

<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { IconName } from '../lib/icon';

	type Props = {
		for: string;
		label: string;
		look?: FieldLook;
		icon?: IconName;
		required?: boolean;
		invalid?: boolean;
		disabled?: boolean;
		readonly?: boolean;
		error?: string;
		hint?: string;
		noteId?: string;
		children: Snippet;
		end?: Snippet;
		/** Under the box, after the note, such as a "forgot password?" link. */
		after?: Snippet;
	};

	let {
		for: control,
		label,
		look = 'default',
		icon,
		required = false,
		invalid = false,
		disabled = false,
		readonly = false,
		error,
		hint,
		noteId,
		children,
		end,
		after
	}: Props = $props();
</script>

<div
	class="field-root"
	data-look={look === 'default' ? undefined : look}
	data-invalid={invalid || undefined}
	data-disabled={disabled || undefined}
	data-readonly={readonly || undefined}
>
	<div class="field-box">
		<label data-part="label" for={control}
			>{#if icon}<i class={icon} aria-hidden="true"></i>{/if}{label}{#if required}<span
					data-part="required-indicator"
					aria-hidden="true">*</span
				>{/if}</label
		>
		{@render children()}
		{@render end?.()}
	</div>

	{#if error || hint || after}
		<div class="under">
			{#if error}
				<p id={noteId} data-part="error-text">{error}</p>
			{:else if hint}
				<p id={noteId} data-part="helper-text">{hint}</p>
			{/if}
			{@render after?.()}
		</div>
	{/if}
</div>

<style>
	label i {
		margin-right: var(--space-1);
		font-size: inherit;
	}

	.under {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		gap: var(--space-2);
	}

	/* A link beside the bottom text (Forgot password?) is VKUI's
	   Footnote too, on the text's line. */
	.under > :global(a) {
		margin-left: auto;
		padding-top: var(--field-bottom-gap);
		font: var(--font-caption);
		white-space: nowrap;
	}
</style>
