<script lang="ts">
	import type { SSOConnection } from '#lib/api/index.js';
	import { Time } from '#lib/components/common/index.js';
	import { Alert, Button, Fact, Facts, List, ListItem, Panel } from '#lib/ui/index.js';
	import type { SSOTab } from './form.svelte';
	import { lifetimeLabel, problemsOf, provedDomains, setupSteps } from './state';

	type Props = {
		connection: SSOConnection;
		canWrite: boolean;
		onTab: (tab: SSOTab) => void;
		onTurnOn: () => void;
		onSignOut: () => void;
		turning: boolean;
	};

	let { connection, canWrite, onTab, onTurnOn, onSignOut, turning }: Props = $props();

	const steps = $derived(setupSteps(connection));
	const ready = $derived(steps.every((step) => step.done));
	const problems = $derived(problemsOf(connection));
	const proved = $derived(provedDomains(connection));

	const rules = $derived<{ title: string; value: string; tab: SSOTab }[]>([
		{
			title: 'Who signs in',
			value:
				proved.length === 0
					? 'Nobody yet: no domain is proved'
					: connection.enforce_domains
						? `Everyone at ${proved.join(', ')}, and only through the provider`
						: `People at ${proved.join(', ')}, who may sign in another way too`,
			tab: 'access'
		},
		{
			title: 'Applications',
			value: connection.limit_applications
				? `Only the chosen ones: ${connection.applications.length}`
				: 'Every application',
			tab: 'access'
		},
		{
			title: 'Signs in again after',
			value: lifetimeLabel(connection.session_lifetime_hours),
			tab: 'access'
		},
		{
			title: 'Second factor',
			value:
				connection.second_factor === 'provider'
					? 'The provider’s own, where a login flow asks for one'
					: 'The account’s own here, where a login flow asks for one',
			tab: 'access'
		},
		{
			title: 'Accounts',
			value: connection.create_users
				? 'Made at the first sign-in'
				: 'Only people who already have an account',
			tab: 'people'
		},
		{
			title: 'Roles from groups',
			value:
				connection.role_mappings.length === 0
					? 'None'
					: `Mapped groups: ${connection.role_mappings.length}`,
			tab: 'people'
		}
	]);
</script>

<div class="overview">
	<div class="main">
		{#each problems as problem (problem.short)}
			<Alert tone="warning">
				{problem.text}
				<Button variant="ghost" size="sm" onclick={() => onTab(problem.tab)}>Open</Button>
			</Alert>
		{/each}

		{#if !ready}
			<Panel title="Set it up" icon="ri-list-check-3" flush>
				<List look="flush" label="Setup steps">
					{#each steps as step, index (step.title)}
						<ListItem title={step.title} description={step.description}>
							{#snippet lead()}
								<span class={['mark', { done: step.done }]}>
									{#if step.done}
										<i class="ri-check-line" aria-hidden="true"></i>
										<span class="sr-only">Done</span>
									{:else}
										{index + 1}
									{/if}
								</span>
							{/snippet}
							{#snippet end()}
								{#if step.tab}
									{@const tab = step.tab}
									<Button
										size="sm"
										variant="outline"
										aria-label="Open: {step.title}"
										onclick={() => onTab(tab)}
									>
										Open
									</Button>
								{:else if canWrite && !step.done}
									<Button
										size="sm"
										loading={turning}
										disabled={proved.length === 0 || turning}
										onclick={onTurnOn}
									>
										Turn on
									</Button>
								{/if}
							{/snippet}
						</ListItem>
					{/each}
				</List>
			</Panel>
		{/if}

		<Panel title="What it does" icon="ri-shield-check-line" flush>
			<List look="flush" label="What it does">
				{#each rules as rule (rule.title)}
					<ListItem title={rule.title} description={rule.value}>
						{#snippet end()}
							<Button
								size="sm"
								variant="ghost"
								aria-label="{canWrite ? 'Change' : 'View'}: {rule.title}"
								onclick={() => onTab(rule.tab)}
							>
								{canWrite ? 'Change' : 'View'}
							</Button>
						{/snippet}
					</ListItem>
				{/each}
			</List>
		</Panel>
	</div>

	<aside>
		<Facts title="Details">
			<Fact label="Protocol">
				{connection.protocol === 'saml' ? 'SAML 2.0' : 'OpenID Connect'}
			</Fact>
			<Fact label="Users">{connection.users}</Fact>
			<Fact label="Created"><Time value={connection.created_at} /></Fact>
			<Fact label="Last changed"><Time value={connection.updated_at} relative /></Fact>
		</Facts>

		{#if canWrite && (connection.users > 0 || connection.enforce_domains)}
			<Button icon="ri-logout-box-r-line" variant="outline" onclick={onSignOut}>
				Sign everyone out
			</Button>
		{/if}
	</aside>
</div>

<style>
	.overview {
		display: grid;
		grid-template-columns: minmax(0, 1fr) 20rem;
		align-items: start;
		gap: var(--space-5);
	}

	.main,
	aside {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
		min-width: 0;
	}

	.mark {
		display: grid;
		place-items: center;
		width: 28px;
		height: 28px;
		border-radius: var(--radius-round);
		background: var(--fill-chip);
		color: var(--color-text-hint);
		font: var(--font-heading-xs);
	}

	.mark.done {
		background: var(--vk-success-soft);
		color: var(--vk-success-text);
	}

	@media (max-width: 72rem) {
		.overview {
			grid-template-columns: minmax(0, 1fr);
		}
	}
</style>
