<script lang="ts">
	import { enhance } from '$app/forms';
	import { fromAction } from 'svelte/attachments';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
</script>

<section>
	<h1>Your account</h1>
	<p>{data.user.email || data.user.phone} · @{data.user.username}</p>
	<form method="POST" action="?/rename" {@attach fromAction(enhance)}>
		<label
			>First name <input name="first_name" value={data.user.first_name} maxlength="100" /></label
		>
		<label>Last name <input name="last_name" value={data.user.last_name} maxlength="100" /></label>
		<button>Save</button>
	</form>
	{#if form?.error}<p class="error">{form.error}</p>{/if}
</section>

<section>
	<h2>Where you are signed in</h2>
	<ul>
		{#each data.sessions as session (session.id)}
			<li>
				{session.user_agent || 'Unknown browser'} · {session.ip} · last used
				{new Date(session.last_used_at).toLocaleString()}
				<form
					method="POST"
					action="?/endSession"
					{@attach fromAction(enhance)}
					style="display: inline"
				>
					<input type="hidden" name="id" value={session.id} />
					<button>Sign out</button>
				</form>
			</li>
		{/each}
	</ul>
</section>
