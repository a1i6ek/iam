<script lang="ts" generics="Value extends string">
	type Props = {
		label: string;
		options: readonly { value: Value; label: string; reset?: boolean; disabled?: boolean }[];
		value: Value;
		onChange: (value: Value) => void;
	};

	let { label, options, value, onChange }: Props = $props();

	let group = $state<HTMLElement | null>(null);

	function onKeydown(event: KeyboardEvent) {
		const usable = options.filter((option) => !option.disabled);
		const at = usable.findIndex((option) => option.value === value);
		const next = {
			ArrowRight: at + 1,
			ArrowDown: at + 1,
			ArrowLeft: at - 1,
			ArrowUp: at - 1,
			Home: 0,
			End: usable.length - 1
		}[event.key];
		if (next === undefined) return;

		event.preventDefault();
		const option = usable[(next + usable.length) % usable.length];
		// Focus follows the arrow at once, to the option moved to: the page may
		// take a moment to confirm the choice (a new range is loaded first).
		group?.querySelector<HTMLElement>(`[data-value="${CSS.escape(option.value)}"]`)?.focus();
		onChange(option.value);
	}
</script>

<div
	class="bg-muted text-muted-foreground inline-flex h-8 w-fit flex-none items-center rounded-full p-[3px]"
	role="radiogroup"
	aria-label={label}
	tabindex="-1"
	bind:this={group}
	onkeydown={onKeydown}
>
	{#each options as option, index (option.value)}
		{@const chosen = option.value === value}
		<button
			type="button"
			role="radio"
			aria-checked={chosen}
			tabindex={chosen ? 0 : -1}
			disabled={option.disabled}
			data-value={option.value}
			class={[
				'focus-visible:border-ring focus-visible:ring-ring/50 inline-flex h-full items-center justify-center rounded-full border border-transparent px-2.5 text-sm font-medium whitespace-nowrap transition-all outline-none focus-visible:ring-[3px] disabled:pointer-events-none disabled:opacity-50',
				chosen
					? 'bg-background text-foreground dark:border-input dark:bg-input/30 shadow-sm'
					: 'text-foreground/60 hover:text-foreground dark:text-muted-foreground dark:hover:text-foreground'
			]}
			onclick={() => onChange(option.value)}
		>
			{option.label}
		</button>
		{#if option.reset && index < options.length - 1}
			<span class="bg-border mx-1 h-4 w-px flex-none" aria-hidden="true"></span>
		{/if}
	{/each}
</div>
