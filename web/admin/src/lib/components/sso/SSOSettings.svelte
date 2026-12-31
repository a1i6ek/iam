<script lang="ts">
	import { enhance } from '$app/forms';
	import { beforeNavigate, goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { untrack } from 'svelte';
	import { createMutation, useQueryClient } from '@tanstack/svelte-query';
	import { ssoApi, type Application, type Role, type SSOConnection } from '#lib/api/index.js';
	import { notify } from '#lib/components/common/index.js';
	import { submit } from '#lib/forms.js';
	import { keys } from '#lib/query/index.js';
	import {
		Badge,
		Button,
		ConfirmDialog,
		DangerZone,
		DetailHeader,
		PageContainer,
		SaveBar,
		SwitchField,
		type Tab,
		Tabs,
		Thumb
	} from '#lib/ui/index.js';
	import AccessTab from './AccessTab.svelte';
	import DomainsTab from './DomainsTab.svelte';
	import { SSOForm, type SSOTab } from './form.svelte';
	import Overview from './Overview.svelte';
	import PeopleTab from './PeopleTab.svelte';
	import ProviderTab from './ProviderTab.svelte';
	import { provedDomains, stateOf, takesAway } from './state';

	type Props = {
		connection: SSOConnection;
		roles: Role[];
		canReadRoles: boolean;
		applications: Application[];
		canReadApplications: boolean;
		issuer: string;
		canWrite: boolean;
		tab: SSOTab;
		onTab: (tab: SSOTab) => void;
	};

	let {
		connection,
		roles,
		canReadRoles,
		applications,
		canReadApplications,
		issuer,
		canWrite,
		tab,
		onTab
	}: Props = $props();

	const queryClient = useQueryClient();

	const form = new SSOForm();
	const id = $derived(connection.id);
	$effect.pre(() => {
		void id;
		untrack(() => form.fill(connection));
	});

	const tabs: Tab[] = [
		{ value: 'overview', label: 'Overview', icon: 'ri-dashboard-line' },
		{ value: 'provider', label: 'Provider', icon: 'ri-plug-line' },
		{ value: 'domains', label: 'Domains', icon: 'ri-global-line' },
		{ value: 'access', label: 'Access', icon: 'ri-shield-keyhole-line' },
		{ value: 'people', label: 'People & roles', icon: 'ri-group-line' }
	];

	const status = $derived(stateOf(connection));
	const proved = $derived(provedDomains(connection));

	const problem = $derived.by(() => {
		const missing = form.missing;
		if (!missing) return undefined;
		if (missing.tab === tab) return missing.text;
		return `${tabs.find((one) => one.value === missing.tab)?.label}: ${missing.text}`;
	});

	let element = $state<HTMLFormElement>();
	let saving = $state(false);

	/* Whether people signed in now are signed out as a change is made: asked
	   wherever the change takes something from them. */
	let endSessions = $state(true);
	let asking = $state<'' | 'save' | 'off' | 'out'>('');
	let agreed = false;
	const taken = $derived(takesAway(connection, form.toInput(false)));

	async function keep(saved: SSOConnection) {
		queryClient.setQueryData(keys.sso.one(saved.id), saved);
		await queryClient.invalidateQueries({ queryKey: keys.sso.list });
	}

	const save = submit<{ connection: SSOConnection }>({
		input: () => [connection.id, { ...form.toInput(false), end_sessions: taken && endSessions }],
		when: () => {
			if (!canWrite || saving || form.missing) return false;
			if (taken && !agreed) {
				ask('save');
				return false;
			}
			agreed = false;
			return true;
		},
		pending: (busy) => (saving = busy),
		done: async ({ connection: saved }) => {
			asking = '';
			form.fill(saved);
			notify.success('Connection saved');
			await keep(saved);
		},
		failed: (err) => {
			asking = '';
			notify.error(err, 'Could not save this connection');
		}
	});

	const change = createMutation(() => ({
		mutationFn: (input: { is_enabled?: boolean; end_sessions?: boolean }) =>
			ssoApi.update(connection.id, input),
		onSuccess: async ({ connection: saved }, input) => {
			asking = '';
			notify.success(
				input.is_enabled === undefined
					? 'Everyone was signed out'
					: `${saved.name} is ${saved.is_enabled ? 'on' : 'off'}`
			);
			await keep(saved);
		},
		onError: (err: unknown) => {
			asking = '';
			notify.error(err, 'Could not change this connection');
		}
	}));

	const remove = createMutation(() => ({
		mutationFn: () => ssoApi.remove(connection.id),
		onSuccess: async () => {
			left = true;
			notify.success(`${connection.name} removed`);
			await goto(resolve('/(panel)/sso'));
			queryClient.removeQueries({ queryKey: keys.sso.one(connection.id) });
			await queryClient.invalidateQueries({ queryKey: keys.sso.list });
		},
		onError: (err: unknown) => {
			confirmingRemove = false;
			notify.error(err, 'Could not remove this connection');
		}
	}));

	let confirmingRemove = $state(false);

	function ask(what: 'save' | 'off' | 'out') {
		endSessions = true;
		asking = what;
	}

	const question = $derived(
		asking === 'off'
			? {
					title: `Turn off ${connection.name}?`,
					description: connection.enforce_domains
						? 'Nobody can sign in through it. People at its domains can sign in with a password or a code again.'
						: 'Nobody can sign in through it until it is on again.',
					label: 'Turn off'
				}
			: asking === 'out'
				? {
						title: 'Sign everyone out?',
						description:
							connection.is_enabled && connection.enforce_domains
								? 'Everyone at its proved domains is signed out on every device, and signs in again through the provider.'
								: 'Everyone who came in through it is signed out on every device, and signs in again.',
						label: 'Sign everyone out'
					}
				: {
						title: 'Save and sign people out?',
						description:
							'New sign-ins follow the change at once. People signed in now may keep the access they have.',
						label: 'Save changes'
					}
	);

	function answer() {
		if (asking === 'off') change.mutate({ is_enabled: false, end_sessions: endSessions });
		else if (asking === 'out') change.mutate({ end_sessions: true });
		else {
			agreed = true;
			element?.requestSubmit();
		}
	}

	let left = $state(false);
	let leavingFor = $state<URL | null>(null);
	let confirmingLeave = $state(false);

	beforeNavigate(({ to, cancel, type }) => {
		if (!canWrite || !form.dirty || left || saving) return;
		cancel();
		if (type !== 'leave' && to) {
			leavingFor = to.url;
			confirmingLeave = true;
		}
	});

	async function leave() {
		left = true;
		confirmingLeave = false;
		// eslint-disable-next-line svelte/no-navigation-without-resolve -- where the panel was going
		if (leavingFor) await goto(leavingFor);
	}
</script>

<PageContainer>
	<DetailHeader
		trail={[{ label: 'SSO integrations', href: resolve('/(panel)/sso') }]}
		title={connection.name}
		identifier={{ value: connection.slug, label: 'Identifier' }}
	>
		{#snippet mark()}<Thumb icon="ri-building-2-line" size="lg" />{/snippet}
		{#snippet tags()}
			<Badge size="sm" tone={status.tone} dot>{status.label}</Badge>
			{#if connection.enforce_domains}<Badge size="sm" tone="info">Required</Badge>{/if}
		{/snippet}
		{#snippet actions()}
			{#if canWrite && connection.is_enabled}
				<Button variant="outline" onclick={() => ask('off')}>Turn off</Button>
			{:else if canWrite && proved.length > 0}
				<Button loading={change.isPending} onclick={() => change.mutate({ is_enabled: true })}>
					Turn on
				</Button>
			{/if}
		{/snippet}
	</DetailHeader>

	<form
		bind:this={element}
		method="POST"
		action="/actions/sso?/update"
		novalidate
		use:enhance={save}
	>
		<Tabs
			{tabs}
			bind:value={() => tab, (value) => onTab(value as SSOTab)}
			label="Connection sections"
		>
			{#snippet panel(value)}
				<div class="panel">
					{#if value === 'overview'}
						<Overview
							{connection}
							{canWrite}
							{onTab}
							turning={change.isPending}
							onTurnOn={() => change.mutate({ is_enabled: true })}
							onSignOut={() => ask('out')}
						/>
						{#if canWrite}
							<div class="danger">
								<DangerZone
									title="Remove this connection"
									description="Everyone who came in through it is signed out. Their accounts stay, and they sign in however else they can."
									onclick={() => (confirmingRemove = true)}
								/>
							</div>
						{/if}
					{:else if value === 'provider'}
						<ProviderTab {form} {connection} {issuer} readOnly={!canWrite} />
					{:else if value === 'domains'}
						<DomainsTab {form} {connection} readOnly={!canWrite} />
					{:else if value === 'access'}
						<AccessTab
							{form}
							{applications}
							{canReadApplications}
							proved={proved.some((domain) => form.domains.includes(domain))}
							readOnly={!canWrite}
						/>
					{:else}
						<PeopleTab {form} {roles} {canReadRoles} readOnly={!canWrite} />
					{/if}
				</div>
			{/snippet}
		</Tabs>

		{#if canWrite && form.dirty}
			<SaveBar
				{saving}
				ready={form.missing === null}
				{problem}
				ondiscard={() => form.fill(connection)}
			/>
		{/if}
	</form>
</PageContainer>

<ConfirmDialog
	bind:open={() => asking !== '', (open) => (asking = open ? asking : '')}
	title={question.title}
	description={question.description}
	tone="warning"
	confirmLabel={question.label}
	busy={saving || change.isPending}
	onconfirm={answer}
>
	{#if asking !== 'out'}
		<SwitchField
			label="Sign people out now"
			description={asking === 'save' && form.enforceDomains
				? 'Everyone at its proved domains signs in again. Off, they stay signed in until their session ends.'
				: 'Everyone who came in through it signs in again. Off, they stay signed in until their session ends.'}
			bind:checked={endSessions}
		/>
	{/if}
</ConfirmDialog>

<ConfirmDialog
	bind:open={confirmingRemove}
	title={`Remove ${connection.name}?`}
	description="Everyone who came in through it is signed out. Their accounts stay. This cannot be undone."
	confirmText={connection.name}
	confirmLabel="Remove connection"
	busy={remove.isPending}
	onconfirm={() => remove.mutate()}
/>

<ConfirmDialog
	bind:open={confirmingLeave}
	title="Leave without saving?"
	description="The changes made to this connection are lost."
	tone="warning"
	confirmLabel="Leave"
	cancelLabel="Stay"
	onconfirm={leave}
/>

<style>
	form {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
	}

	.danger {
		margin-top: var(--space-5);
	}
</style>
