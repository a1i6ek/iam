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
		<a href="/auth/login" data-sveltekit-reload>Sign in</a>
	</section>
{:else}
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
