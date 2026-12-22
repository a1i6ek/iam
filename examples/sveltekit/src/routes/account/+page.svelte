<script lang="ts">
	import { enhance } from '$app/forms';
	import { fromAction } from 'svelte/attachments';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
</script>

{#if form?.error}<p class="error">{form.error}</p>{/if}
{#if form?.done}<p class="done">{form.done}</p>{/if}

<section>
	<h1>Your account</h1>
	<p>{[data.user.email, data.user.phone].filter(Boolean).join(' · ')} · @{data.user.username}</p>
	<form method="POST" action="?/rename" {@attach fromAction(enhance)}>
		<label
			>First name <input name="first_name" value={data.user.first_name} maxlength="100" /></label
		>
		<label>Last name <input name="last_name" value={data.user.last_name} maxlength="100" /></label>
		<button>Save</button>
	</form>
</section>

<!-- A password goes only with an address: an account that signs in by
     codes or providers alone has none to change. -->
{#if data.user.has_password}
	<section>
		<h2>Password</h2>
		<form method="POST" action="?/password" {@attach fromAction(enhance)}>
			<label
				>Current password
				<input
					name="current_password"
					type="password"
					autocomplete="current-password"
					required
				/></label
			>
			<label
				>New password
				<input name="new_password" type="password" autocomplete="new-password" required /></label
			>
			<button>Change password</button>
		</form>
	</section>
{/if}

<section>
	<h2>Signed in with</h2>
	<ul>
		{#each data.connections as connection (connection.provider)}
			<li>{connection.provider} {connection.email ? `· ${connection.email}` : ''}</li>
		{:else}
			<li>No social accounts.</li>
		{/each}
	</ul>
</section>

<section>
	<h2>Where you are signed in</h2>
	<ul>
		{#each data.sessions as session (session.id)}
			<li>
				{session.user_agent || 'Unknown browser'} · {session.ip} · last used
				{new Date(session.last_used_at).toLocaleString()}
				{#if session.current}
					<strong>this one</strong>
				{:else}
					<form method="POST" action="?/endSession" {@attach fromAction(enhance)} class="inline">
						<input type="hidden" name="id" value={session.id} />
						<button>Sign out</button>
					</form>
				{/if}
			</li>
		{/each}
	</ul>
</section>

<section>
	<h2>Apps with access</h2>
	<ul>
		{#each data.applications as app (app.client_id)}
			<li>
				{app.name} · <code>{app.scopes.join(' ')}</code>
				<form method="POST" action="?/disconnect" {@attach fromAction(enhance)} class="inline">
					<input type="hidden" name="client_id" value={app.client_id} />
					<button>Remove</button>
				</form>
			</li>
		{:else}
			<li>None.</li>
		{/each}
	</ul>
</section>

<section>
	<h2>Delete account</h2>
	{#if data.user.delete_after}
		<p>
			Your account will be deleted on {new Date(data.user.delete_after).toLocaleDateString()}. Until
			then it works as before.
		</p>
		<form method="POST" action="?/keep" {@attach fromAction(enhance)}>
			<button>Keep my account</button>
		</form>
	{:else}
		<p>Your account is deleted a week after you ask, and you can change your mind until then.</p>
		<form method="POST" action="?/delete" {@attach fromAction(enhance)}>
			{#if data.user.has_password}
				<label
					>Your password
					<input
						name="current_password"
						type="password"
						autocomplete="current-password"
						required
					/></label
				>
			{/if}
			<button class="danger">Delete my account</button>
		</form>
	{/if}
</section>

<style>
	.inline {
		display: inline;
	}
	.done {
		color: #1a7f37;
	}
	.danger {
		color: #cf222e;
	}
</style>
