<script lang="ts">
	import Code from './Code.svelte';
	import CopyButton from './CopyButton.svelte';

	/** An identifier in a table, copied whole: pressing it opens no row. */
	type Props = {
		value: string;
		/** What is shown of it, where that is less. */
		shown?: string;
		/** What it is, for the copy button's name. */
		label: string;
	};

	let { value, shown = value, label }: Props = $props();
</script>

<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
<span class="cell-code" onclick={(event) => event.stopPropagation()}>
	<Code tone="quiet" truncate title={value}>{shown}</Code>
	<CopyButton {value} {label} />
</span>

<style>
	.cell-code {
		display: inline-flex;
		align-items: center;
		gap: var(--space-1);
		max-width: 16rem;
	}
</style>
