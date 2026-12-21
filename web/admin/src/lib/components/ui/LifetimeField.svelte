<script lang="ts">
	import {
		CUSTOM_LIFETIME,
		lifetimeChoice,
		lifetimeChoices,
		lifetimeMinutes
	} from '#lib/utils/lifetime.js';
	import Input from './Input.svelte';
	import Select from './Select.svelte';

	type Props = {
		label: string;
		/** Minutes, as typed; empty for the inherited lifetime. */
		minutes: string;
		maxMinutes: number;
		/** What no lifetime of its own uses, offered first when given. */
		inherited?: string;
		readOnly?: boolean;
	};

	let { label, minutes = $bindable(), maxMinutes, inherited, readOnly }: Props = $props();

	const choices = $derived(lifetimeChoices(maxMinutes, inherited));

	// Custom stays chosen while its number is typed, even one that is a preset's.
	let custom = $state(false);
	const choice = $derived(custom ? CUSTOM_LIFETIME : lifetimeChoice(minutes, choices));

	function choose(next: string) {
		custom = next === CUSTOM_LIFETIME;
		minutes = lifetimeMinutes(next, minutes);
	}
</script>

<!-- The usual lifetimes as a list, and a number for any other: an API that
     checks tokens itself learns of a sign-out only when one expires. -->
<div class="lifetime">
	<Select
		{label}
		value={choice}
		options={choices}
		onChange={choose}
		{readOnly}
		hint="APIs that check tokens themselves see a sign-out only when the token expires."
	/>

	{#if choice === CUSTOM_LIFETIME}
		<Input
			label="{label} in minutes"
			bind:value={minutes}
			type="number"
			min="1"
			max={maxMinutes}
			suffix="minutes"
			required
		/>
	{/if}
</div>

<style>
	.lifetime {
		display: grid;
		gap: var(--space-3);
	}
</style>
