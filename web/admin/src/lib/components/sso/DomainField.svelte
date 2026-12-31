<script lang="ts">
	import { Button, TextField } from '#lib/ui/index.js';

	type Props = { domains: string[] };

	let { domains = $bindable() }: Props = $props();

	let typed = $state('');

	const normalize = (domain: string) =>
		domain.trim().toLowerCase().replace(/^@/, '').replace(/\.$/, '');

	function add() {
		const added = typed.split(/[\s,;]+/).map(normalize);
		domains = [...new Set([...domains, ...added.filter((domain) => domain !== '')])];
		typed = '';
	}

	function keydown(event: KeyboardEvent) {
		if (event.key !== 'Enter') return;
		event.preventDefault();
		add();
	}
</script>

<div class="add">
	<TextField
		label="Add a domain"
		bind:value={typed}
		placeholder="acme.com"
		onkeydown={keydown}
		autocomplete="off"
		autocapitalize="none"
		spellcheck={false}
	/>
	<Button icon="ri-add-line" variant="outline" onclick={add} disabled={typed.trim() === ''}>
		Add
	</Button>
</div>

<style>
	.add {
		display: grid;
		grid-template-columns: minmax(0, 1fr) auto;
		align-items: end;
		gap: var(--space-2);
	}
</style>
