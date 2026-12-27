<script lang="ts">
	import { Checkbox } from '#lib/ui/index.js';
	import { countryList } from '#lib/utils/phone.js';

	type Props = {
		value: string[];
		disabled?: boolean;
	};

	let { value = $bindable(), disabled = false }: Props = $props();

	const every = countryList();

	let search = $state('');
	let onlyChosen = $state(false);

	let ticked = $state([...value]);
	const ordered = $derived([
		...ticked.flatMap((code) => every.filter((country) => country.code === code)),
		...every.filter((country) => !ticked.includes(country.code))
	]);

	const shown = $derived.by(() => {
		const query = search.trim().toLowerCase().replace(/^\+/, '');
		return ordered.filter(
			(country) =>
				(!onlyChosen || value.includes(country.code)) &&
				(query === '' ||
					country.name.toLowerCase().includes(query) ||
					country.code.toLowerCase() === query ||
					country.dial.slice(1).startsWith(query))
		);
	});

	function toggle(code: string, on: boolean) {
		value = on ? [...value, code] : value.filter((chosen) => chosen !== code);
	}
</script>

<div class="checklist" data-disabled={disabled || undefined}>
	<div class="bar">
		<label class="search">
			<i class="ri-search-line" aria-hidden="true"></i>
			<span class="sr-only">Search countries</span>
			<input
				type="search"
				placeholder="Search by name, code or +dial code"
				autocomplete="off"
				spellcheck={false}
				bind:value={search}
				{disabled}
			/>
		</label>
		<div class="only">
			<Checkbox
				label="Ticked only ({value.length})"
				checked={onlyChosen}
				onchange={(checked) => (onlyChosen = checked)}
				{disabled}
			/>
		</div>
	</div>

	<ul aria-label="Countries">
		{#each shown as country (country.code)}
			<li>
				<span class="name">
					<Checkbox
						label="{country.flag}  {country.name}"
						checked={value.includes(country.code)}
						onchange={(checked) => toggle(country.code, checked)}
						{disabled}
					/>
				</span>
				<span class="code">{country.dial}</span>
			</li>
		{:else}
			<li class="none">No country matches.</li>
		{/each}
	</ul>
</div>

<style>
	.checklist {
		overflow: hidden;
		border: var(--vk-border-width) solid var(--color-border);
		border-radius: var(--radius-md);
	}

	.bar {
		display: flex;
		align-items: center;
		gap: var(--space-3);
		padding: var(--space-2) var(--space-3);
		border-bottom: var(--vk-border-width) solid var(--color-border);
		background: var(--color-well);
	}

	.search {
		display: flex;
		flex: 1;
		align-items: center;
		gap: var(--space-2);
		min-width: 0;
		color: var(--color-text-hint);
	}

	.search input {
		flex: 1;
		min-width: 0;
		height: var(--control-height);
		border: 0;
		background: transparent;
		color: var(--color-text);
		font: var(--font-body);
		outline: none;
	}

	.only {
		flex-shrink: 0;
	}

	ul {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(15rem, 1fr));
		max-height: 20rem;
		margin: 0;
		padding: var(--space-1);
		overflow-y: auto;
		list-style: none;
	}

	li {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		min-height: var(--control-height);
		padding: 0 var(--space-2);
		border-radius: var(--radius-sm);
		font: var(--font-body);
	}

	li:hover {
		background: var(--vk-hover);
	}

	.name {
		flex: 1;
		min-width: 0;
		overflow: hidden;
		white-space: nowrap;
	}

	.code {
		color: var(--color-text-hint);
		font: var(--font-body-sm);
		font-variant-numeric: tabular-nums;
	}

	.none {
		padding: var(--space-3);
		color: var(--color-text-hint);
		font: var(--font-body);
	}

	[data-disabled] {
		opacity: 0.6;
	}
</style>
