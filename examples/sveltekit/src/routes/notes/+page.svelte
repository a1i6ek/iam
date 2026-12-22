<script lang="ts">
	import { enhance } from '$app/forms';
	import { fromAction } from 'svelte/attachments';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
</script>

<section>
	<h1>Notes</h1>
	{#if data.moderator}
		<p>
			Your token holds <code>notes.manage</code>: these are everyone's notes, and you may delete
			any.
		</p>
	{/if}
	<form method="POST" action="?/add" {@attach fromAction(enhance)}>
		<input name="text" placeholder="A note" aria-label="Note" required maxlength="1000" />
		<button>Add</button>
	</form>
	{#if form?.error}<p class="error">{form.error}</p>{/if}
	<ul>
		{#each data.notes as note (note.id)}
			<li>
				{note.text}
				{#if note.owner !== data.subject}<small>by {note.owner}</small>{/if}
				{#if note.owner === data.subject || data.moderator}
					<form method="POST" action="?/delete" {@attach fromAction(enhance)} class="inline">
						<input type="hidden" name="id" value={note.id} />
						<button>Delete</button>
					</form>
				{/if}
			</li>
		{:else}
			<li>No notes yet.</li>
		{/each}
	</ul>
</section>

<style>
	.inline {
		display: inline;
	}
</style>
