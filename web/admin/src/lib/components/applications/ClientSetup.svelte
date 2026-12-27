<script lang="ts">
	import type { APIAccess, Application } from '#lib/api/index.js';
	import { CodeBlock } from '#lib/components/common/index.js';
	import { CopyButton } from '#lib/ui/index.js';
	import { profiles } from './applications';

	type Props = {
		application: Application;
		/** A client secret just made. It exists outside the application this
		    once: only its hash is kept. */
		secret?: string;
		access?: APIAccess[];
	};

	let { application, secret = '', access }: Props = $props();

	/** The first API it may call: its identifier is the resource tokens are asked for. */
	const api = $derived((access ?? []).find((it) => it.authorized));

	type Row = { label: string; value: string; copy: string; secret?: boolean };

	const issuer = $derived(application.issuer.replace(/\/+$/, ''));
	const kind = $derived(profiles[application.profile]);
	const signsIn = $derived(application.grant_types.includes('authorization_code'));
	const deviceFlow = $derived(
		application.grant_types.includes('urn:ietf:params:oauth:grant-type:device_code')
	);

	/** The sites a browser may call from for it: those listed, or for a web or SPA app its
	    redirect URIs' origins. */
	const origins = $derived(
		application.allowed_origins.length > 0
			? application.allowed_origins
			: application.profile === 'web' || application.profile === 'spa'
				? [
						...new Set(
							application.redirect_uris
								.map((uri) => {
									try {
										return new URL(uri).origin;
									} catch {
										return '';
									}
								})
								.filter((origin) => origin.startsWith('http'))
						)
					]
				: []
	);

	const rows = $derived<Row[]>([
		{ label: 'Issuer', value: issuer, copy: 'issuer' },
		{
			label: 'Discovery document',
			value: `${issuer}/.well-known/openid-configuration`,
			copy: 'discovery document address'
		},
		{
			label: 'Authorization endpoint',
			value: `${issuer}/oauth2/authorize`,
			copy: 'authorization endpoint'
		},
		{ label: 'Token endpoint', value: `${issuer}/oauth2/token`, copy: 'token endpoint' },
		{ label: 'UserInfo endpoint', value: `${issuer}/oauth2/userinfo`, copy: 'userinfo endpoint' },
		{ label: 'JWKS URI', value: `${issuer}/.well-known/jwks.json`, copy: 'JWKS address' },
		{ label: 'Logout endpoint', value: `${issuer}/oauth2/logout`, copy: 'logout endpoint' },
		{
			label: 'Client authentication',
			value: application.token_auth_method,
			copy: 'client authentication method'
		},
		{ label: 'Client ID', value: application.client_id, copy: 'client ID' },
		...(secret
			? [{ label: 'Client secret', value: secret, copy: 'client secret', secret: true }]
			: []),
		...(signsIn
			? application.redirect_uris.map((uri) => ({
					label: 'Redirect URI',
					value: uri,
					copy: 'redirect URI'
				}))
			: []),
		...(origins.length > 0
			? [{ label: 'Allowed origins', value: origins.join(' '), copy: 'allowed origins' }]
			: []),
		...(api
			? [{ label: `Resource · ${api.name}`, value: api.identifier, copy: `${api.name} identifier` }]
			: []),
		...(application.scopes.length > 0
			? [{ label: 'Scopes', value: application.scopes.join(' '), copy: 'scopes' }]
			: [])
	]);

	const steps = $derived(
		[
			signsIn &&
				'Send a PKCE code_challenge with the S256 method on every authorization request. It is always required, and there is no setting to turn it off.',
			application.require_pushed_authorization_requests &&
				`Push each authorization request to ${issuer}/oauth2/par first, then send only the request_uri it answers to the authorization endpoint.`,
			deviceFlow &&
				`Start a sign-in on the device at ${issuer}/oauth2/device_authorization, show the code it answers, and poll the token endpoint.`,
			application.profile === 'machine' &&
				'Ask for tokens with grant_type=client_credentials and resource set to the identifier of the API it calls. A token lasts at most fifteen minutes.',
			application.token_auth_method === 'private_key_jwt' &&
				'Authenticate at the token endpoint with a JWT signed by its own key (private_key_jwt). Generate its key, or register the public key it already has, under Credentials.',
			application.token_auth_method === 'client_secret_basic' &&
				'Authenticate at the token endpoint with the client ID and secret in an HTTP Basic header.',
			application.token_auth_method === 'client_secret_post' &&
				'Authenticate at the token endpoint with client_id and client_secret in the request body.',
			kind.public &&
				'It has no secret: a public client sends its client_id and proves itself with PKCE.',
			!secret &&
				application.has_secret &&
				'The client secret is shown only when it is made. Lost it? Rotate it under Credentials and give the application the new one.'
		].filter((step): step is string => typeof step === 'string')
	);

	const config = $derived(
		JSON.stringify(
			{
				issuer,
				client_id: application.client_id,
				...(secret ? { client_secret: secret } : {}),
				...(signsIn ? { redirect_uris: application.redirect_uris } : {}),
				scope: application.scopes.join(' ')
			},
			null,
			2
		)
	);

	let panel: HTMLElement;

	$effect(() => {
		if (!secret) return;
		const still = window.matchMedia?.('(prefers-reduced-motion: reduce)').matches ?? true;
		panel.scrollIntoView?.({ behavior: still ? 'auto' : 'smooth', block: 'start' });
	});
</script>

<section class="setup" aria-labelledby="setup-title" bind:this={panel}>
	<header>
		<h2 id="setup-title">Connect {application.name}</h2>
		<p>Give the application these. Each has its own copy button.</p>
	</header>

	{#if secret}
		<div class="once" role="status">
			<i class="ri-error-warning-line" aria-hidden="true"></i>
			<div>
				<strong>Copy the client secret now</strong>
				<p>
					It is shown this once: only its hash is kept. If it is lost, rotate it and give the
					application the new one.
				</p>
			</div>
		</div>
	{/if}

	<dl data-ground="card">
		{#each rows as row, index (index)}
			<div class="row" class:secret={row.secret}>
				<dt>{row.label}</dt>
				<dd>
					<code>{row.value}</code>
					<CopyButton value={row.value} label={row.copy} />
				</dd>
			</div>
		{/each}
	</dl>

	{#if steps.length > 0}
		<div class="steps">
			<h3>What the client has to do</h3>
			<ul>
				{#each steps as step (step)}
					<li>{step}</li>
				{/each}
			</ul>
		</div>
	{/if}

	<CodeBlock code={config} title="All of it, as JSON" copy="settings as JSON" />
</section>

<style>
	.setup {
		display: grid;
		gap: var(--space-4);
		scroll-margin-top: var(--space-5);
	}

	h2,
	h3 {
		font: var(--font-body);
		margin: 0;
	}

	h3 {
		font: var(--font-body);
	}

	header p {
		font: var(--font-body-sm);
		margin: var(--nudge-2) 0 0;
		color: var(--color-text-hint);
	}

	.once {
		display: flex;
		align-items: flex-start;
		gap: var(--space-2);
		padding: var(--space-3) var(--space-4);
		border: var(--vk-border-width) solid var(--color-success);
		border-radius: var(--radius-box);
		background: var(--vk-success-soft);
		color: var(--color-success);
	}

	.once i {
		font: var(--font-body);
	}

	.once p {
		font: var(--font-body);
		margin: var(--nudge-2) 0 0;
		color: var(--color-text);
	}

	dl {
		display: grid;
		margin: 0;
		border-radius: var(--radius-surface);
		background: var(--color-surface);
		box-shadow: var(--shadow-card);
	}

	.row {
		display: grid;
		grid-template-columns: 11rem minmax(0, 1fr);
		gap: var(--space-3);
		align-items: center;
		padding: var(--space-2) var(--space-3);
	}

	.row + .row {
		border-top: var(--vk-border-width) solid var(--color-border);
	}

	.row.secret {
		background: var(--vk-success-soft);
	}

	dt {
		font: var(--font-body-sm);
		color: var(--color-text-hint);
	}

	dd {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		min-width: 0;
		margin: 0;
	}

	code {
		font: var(--font-body);
		flex: 1;
		min-width: 0;
		font-family: var(--font-family-mono);
		overflow-wrap: anywhere;
	}

	.steps ul {
		font: var(--font-body);
		display: grid;
		gap: var(--space-2);
		margin: var(--space-2) 0 0;
		padding-left: var(--space-5);
	}

	@media (max-width: 40rem) {
		.row {
			grid-template-columns: minmax(0, 1fr);
			gap: var(--nudge-4);
		}
	}
</style>
