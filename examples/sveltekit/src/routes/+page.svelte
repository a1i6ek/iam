<script lang="ts">
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
</script>

{#if !data.signedIn}
	<section>
		<h1>Sign in with IAM</h1>
		<p>
			This app signs in with the authorization code flow and PKCE, keeps the tokens in a sealed
			cookie on its own server, and calls a protected API for you.
		</p>
		<p>
			IAM's sign-in page offers every way in its login flow allows: a code by email or phone (which
			also makes a new account), a password with its reset link, and social providers. Nothing here
			builds them.
		</p>
		<a href="/auth/login" data-sveltekit-reload>Sign in</a>
	</section>
{:else}
	<section>
		<h2>Permissions</h2>
		<p>
			The token's scopes are what you may do; your roles in IAM grant them
			{#if data.roles.length}(yours: {data.roles.join(', ')}){/if}.
		</p>
		<ul class="permissions">
			{#each data.permissions as permission (permission.scope)}
				<li class={{ held: permission.held }}>
					{permission.held ? '✓' : '✗'}
					{permission.what} <code>{permission.scope}</code>
				</li>
			{/each}
		</ul>
	</section>
	<section>
		<h2>From the ID token</h2>
		<pre>{JSON.stringify(data.idToken, null, 2)}</pre>
	</section>
	<section>
		<h2>From IAM's userinfo</h2>
		<pre>{JSON.stringify(data.userinfo, null, 2)}</pre>
	</section>
	<section>
		<h2>What the API sees (GET /api/me)</h2>
		<pre>{JSON.stringify(data.seenByApi, null, 2)}</pre>
	</section>
{/if}

<style>
	.permissions {
		list-style: none;
		padding: 0;
		color: #6e7781;
	}
	.held {
		color: #1a7f37;
	}
</style>
