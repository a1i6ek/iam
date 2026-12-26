<script lang="ts" generics="Value extends string">
	import * as Shadcn from '#lib/components/shadcn/select/index.js';
	import type { IconName } from './icon';
	import Field from './Field.svelte';
	import { optionsOf, type SelectOption } from './select';

	type Props = {
		label: string;
		value: Value[];
		options: readonly (Value | SelectOption<Value>)[];
		placeholder?: string;
		icon?: IconName;
		hint?: string;
		disabled?: boolean;
		clearable?: boolean;
		compact?: boolean;
		name?: string;
		id?: string;
		onChange?: (value: Value[]) => void;
	};

	let {
		label,
		value = $bindable(),
		options,
		placeholder = 'Select…',
		icon,
		hint,
		disabled,
		clearable = false,
		compact = false,
		name,
		id,
		onChange
	}: Props = $props();

	const items = $derived(optionsOf(options));
	const chosen = $derived(items.filter((item) => value.includes(item.value)));
	const summary = $derived(
		chosen.length === 0
			? placeholder
			: (chosen[0].label ?? chosen[0].value) + (chosen.length > 1 ? ` +${chosen.length - 1}` : '')
	);
	const gutter = $derived(items.some((item) => item.icon));
	const canClear = $derived(clearable && value.length > 0 && !disabled);

	let open = $state(false);
	let trigger = $state<HTMLElement | null>(null);
	// A compact field draws its label inside the box: the list hangs from
	// the whole box, as wide as it, not from the button after the label.
	const anchor = $derived(trigger?.closest<HTMLElement>('.field-box[data-compact]') ?? trigger);

	function choose(next: string[]) {
		value = next as Value[];
		onChange?.(value);
	}
</script>

<Field {label} {icon} {hint} {disabled} {compact} {open} {id}>
	{#snippet children(control)}
		<Shadcn.Root
			type="multiple"
			{name}
			{disabled}
			{value}
			bind:open
			onValueChange={choose}
			items={items.map((item) => ({
				value: item.value,
				label: item.label ?? item.value,
				disabled: item.disabled
			}))}
		>
			<div class="relative flex min-w-0">
				<Shadcn.Trigger
					bind:ref={trigger}
					id={control.id}
					aria-describedby={control['aria-describedby']}
					class={['w-full min-w-0', canClear && '[&>[data-slot=select-value]]:mr-7']}
				>
					<span
						data-slot="select-value"
						class={['truncate', chosen.length === 0 && 'text-muted-foreground']}>{summary}</span
					>
				</Shadcn.Trigger>
				{#if canClear}
					<button
						type="button"
						class="text-muted-foreground hover:text-foreground focus-visible:ring-ring/50 absolute top-1/2 right-8 flex size-6 -translate-y-1/2 items-center justify-center rounded-full outline-none focus-visible:ring-3"
						aria-label="Clear {label}"
						onclick={() => choose([])}
					>
						<i class="ri-close-line" aria-hidden="true"></i>
					</button>
				{/if}
			</div>

			<Shadcn.Content
				customAnchor={anchor}
				class="max-h-72 w-(--bits-select-anchor-width) min-w-48"
			>
				{#each items as item (item.value)}
					<Shadcn.Item
						value={item.value}
						label={item.label ?? item.value}
						disabled={item.disabled}
						class={item.description ? 'items-start rounded-xl' : undefined}
					>
						{#if item.icon}
							<i class="{item.icon} mt-0.5 text-base leading-none" aria-hidden="true"></i>
						{:else if gutter}
							<span class="w-4 flex-none"></span>
						{/if}
						<span class="flex min-w-0 flex-col">
							<span>{item.label ?? item.value}</span>
							{#if item.description}
								<span class="text-muted-foreground text-xs text-pretty">{item.description}</span>
							{/if}
						</span>
					</Shadcn.Item>
				{:else}
					<p class="text-muted-foreground px-2.5 py-1.5 text-sm">Nothing to choose from</p>
				{/each}
			</Shadcn.Content>
		</Shadcn.Root>
	{/snippet}
</Field>
