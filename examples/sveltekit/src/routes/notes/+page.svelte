<script lang="ts">
	import { enhance } from '$app/forms';
	import { fromAction } from 'svelte/attachments';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
</script>

<section>
	<h1>Notes</h1>
	<form method="POST" action="?/add" {@attach fromAction(enhance)}>
		<input name="text" placeholder="A note" aria-label="Note" required maxlength="1000" />
		<button>Add</button>
	</form>
	{#if form?.error}<p class="error">{form.error}</p>{/if}
	<ul>
		{#each data.notes as note, index (index)}
			<li>{note.text}</li>
		{:else}
			<li>No notes yet.</li>
		{/each}
	</ul>
</section>
