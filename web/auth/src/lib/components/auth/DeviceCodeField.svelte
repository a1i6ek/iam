<script lang="ts">
	import { formatUserCode } from '#lib/utils/device.js';
	import { TextField } from '#lib/ui/index.js';

	type Props = {
		label: string;
		value: string;
		hint?: string;
		error?: string;
		disabled?: boolean;
		autofocus?: boolean;
	};

	let {
		label,
		value = $bindable(''),
		hint,
		error,
		disabled = false,
		autofocus = false
	}: Props = $props();
</script>

<div class="code">
	<TextField
		{label}
		{hint}
		{error}
		{disabled}
		{autofocus}
		bind:value={() => value, (typed) => (value = formatUserCode(typed))}
		autocomplete="off"
		autocapitalize="characters"
		spellcheck={false}
		maxlength={9}
		placeholder="BCDF-GHJK"
	/>
</div>

<style>
	.code :global(input) {
		font-family: var(--font-family-mono);
		font-size: var(--font-size-2xl);
		letter-spacing: 0.15em;
		text-align: center;
	}
</style>
