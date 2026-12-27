<script lang="ts">
	import { useQueryClient } from '@tanstack/svelte-query';
	import type { StarterSet } from '#lib/api/index.js';
	import { BRAND } from '#lib/brand.js';
	import { submit } from '#lib/forms.js';
	import { notify } from '#lib/components/common/index.js';
	import { Alert, Button, FullscreenDialog, TextField } from '#lib/ui/index.js';
	import { keys } from '#lib/query/index.js';
	import CreatedApplication from './CreatedApplication.svelte';
	import ValueList from './ValueList.svelte';

	let { open = $bindable(false) }: { open: boolean } = $props();

	const queryClient = useQueryClient();

	let name = $state('');
	let website = $state('');
	let mobile = $state('');
	let backend = $state('');
	let backendTouched = $state(false);
	let saving = $state(false);
	let problem = $state('');
	let made = $state<StarterSet | null>(null);

	const ready = $derived(
		[name, website, mobile, backend].every((value) => value.trim() !== '') && !saving
	);

	$effect(() => {
		if (open) return;
		name = website = mobile = backend = problem = '';
		backendTouched = false;
		made = null;
	});

	function suggestBackend() {
		if (backendTouched) return;
		try {
			const host = new URL(website.trim()).hostname.replace(/^www\./, '');
			backend = host && host !== 'localhost' ? `https://api.${host}` : '';
		} catch {
			backend = '';
		}
	}

	const create = submit<StarterSet>({
		input: () => [
			{
				name: name.trim(),
				website_callback_url: website.trim(),
				mobile_callback_url: mobile.trim(),
				api_identifier: backend.trim()
			}
		],
		when: () => ready,
		pending: (busy) => (saving = busy),
		done: async (result) => {
			problem = '';
			made = result;
			notify.success('Website, mobile app and API created');
			await Promise.all([
				queryClient.invalidateQueries({ queryKey: keys.applications.all }),
				queryClient.invalidateQueries({ queryKey: keys.apis.all })
			]);
		},
		failed: (err) => {
			problem = err.message;
		}
	});
</script>

{#snippet actions()}
	{#if made}
		<Button onclick={() => (open = false)}>Done</Button>
	{:else}
		<Button variant="outline" onclick={() => (open = false)} disabled={saving}>Cancel</Button>
		<Button type="submit" loading={saving} disabled={!ready}>Create all three</Button>
	{/if}
{/snippet}

<FullscreenDialog
	bind:open
	{actions}
	title={made ? `${made.api.name} and its apps` : 'Quick setup'}
	action="/actions/applications?/starter"
	onsubmit={create}
>
	{#if made}
		<div class="made">
			<CreatedApplication application={made.website} secret={made.website_client_secret} />
			<CreatedApplication application={made.mobile} secret="" />
			<section class="api" aria-labelledby="api-title">
				<h2 id="api-title">{made.api.name}</h2>
				<p>
					Both apps may ask for tokens for it: they send its identifier as
					<code>resource</code> when signing in. Your backend accepts only tokens whose audience is this
					identifier, checking them with the issuer’s keys.
				</p>
				<ValueList
					values={[
						{ label: 'Identifier', value: made.api.identifier, copy: 'Copy the identifier' }
					]}
				/>
			</section>
		</div>
	{:else}
		<div class="basics">
			<p class="note">
				Makes the usual three at once: a website and a mobile app that sign people in, and your
				backend API they call, both already allowed to. People stay signed in until they sign out.
			</p>

			<TextField
				label="Name"
				bind:value={name}
				placeholder={BRAND.company}
				required
				autofocus
				hint="Shown to people on the sign-in pages, as “{BRAND.company} website” and “{BRAND.company} mobile app”."
			/>
			<TextField
				label="Website callback URL"
				bind:value={website}
				oninput={suggestBackend}
				placeholder="https://example.com/auth/callback"
				hint="The address on your website’s server that finishes signing in. https, or http on localhost while you develop."
				required
			/>
			<TextField
				label="Mobile app callback URL"
				bind:value={mobile}
				placeholder="com.example.app:/callback"
				hint="Your app’s own scheme, or a Universal Link or App Link it claims."
				required
			/>
			<TextField
				label="Backend address"
				bind:value={backend}
				oninput={() => (backendTouched = true)}
				placeholder="https://api.example.com"
				hint="Its identifier: the audience of the tokens it accepts. It cannot change later."
				required
			/>

			<p class="note">Everything else is set for each kind: you can change it later.</p>

			{#if problem}
				<Alert>{problem}</Alert>
			{/if}
		</div>
	{/if}
</FullscreenDialog>

<style>
	.basics,
	.made {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
		max-width: 36rem;
	}

	.made {
		gap: var(--space-6);
	}

	.api h2 {
		margin: 0 0 var(--space-1);
		font: var(--font-heading-xs);
	}

	.api p,
	.note {
		margin: 0 0 var(--space-3);
		color: var(--color-text-hint);
		font: var(--font-body);
	}

	.note {
		margin: 0;
	}

	code {
		font-family: var(--font-family-mono);
	}
</style>
