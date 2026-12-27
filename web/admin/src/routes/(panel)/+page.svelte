<script lang="ts">
	import { goto, refreshAll } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { navigating } from '$app/state';
	import type { Overview, OverviewDays } from '#lib/api/index.js';
	import { countOf } from '#lib/utils/format.js';
	import { pageTitle } from '#lib/brand.js';
	import { countDelta, rateDelta, successRate } from '#lib/components/activity/deltas.js';
	import { logsHref } from '#lib/components/activity/filters.js';
	import ActivityFeed from '#lib/components/activity/ActivityFeed.svelte';
	import ChartSkeleton from '#lib/components/activity/ChartSkeleton.svelte';
	import DailyChart, { type Series } from '#lib/components/activity/DailyChart.svelte';
	import Inventory from '#lib/components/activity/Inventory.svelte';
	import NeedsAttention from '#lib/components/activity/NeedsAttention.svelte';
	import SignInHealth from '#lib/components/activity/SignInHealth.svelte';
	import SignInMethods from '#lib/components/activity/SignInMethods.svelte';
	import TopActors from '#lib/components/activity/TopActors.svelte';
	import SessionList from '#lib/components/profile/SessionList.svelte';
	import {
		Badge,
		EmptyState,
		IconButton,
		Loadable,
		Button,
		Note,
		PageHeader,
		Panel,
		SegmentedControl,
		StatCard
	} from '#lib/ui/index.js';
	import { steady } from '#lib/state/steady.svelte.js';
	import { can, canAnywhere } from '#lib/permissions.js';
	import type { PageData } from './$types';

	let { data }: { data: PageData } = $props();

	const admin = $derived(data.admin);
	const overview = $derived(data.overview);

	const ranges: { value: `${OverviewDays}`; label: string }[] = [
		{ value: '7', label: '7 days' },
		{ value: '14', label: '14 days' },
		{ value: '30', label: '30 days' },
		{ value: '90', label: '90 days' }
	];

	async function pick(days: string) {
		const path = resolve('/(panel)');
		// resolve() has already applied any base path; the query is only
		// appended to what it returned.
		// eslint-disable-next-line svelte/no-navigation-without-resolve
		await goto(days === '14' ? path : `${path}?days=${days}`, { reset: false });
	}

	const logsPage = resolve('/(panel)/logs');

	const rangeStart = $derived(overview?.daily[0]?.day ?? '');

	const links = $derived({
		day: (day: string) => logsHref(logsPage, { from: day, to: day }),
		actor: (actor: string) => logsHref(logsPage, { actor, from: rangeStart }),
		refused: logsHref(logsPage, { kind: 'refused', from: rangeStart }),
		access: logsHref(logsPage, { kind: 'access', from: rangeStart })
	});

	let refreshing = $state(false);

	async function refresh() {
		refreshing = true;
		try {
			await Promise.all([refreshAll(), new Promise((done) => setTimeout(done, 400))]);
		} finally {
			refreshing = false;
		}
	}

	type Day = Overview['daily'][number];

	const count = (n: number) => n.toLocaleString('en');

	// The page loading itself again: another range, or the logo pressed here.
	const reloading = steady(
		() => navigating.to?.route.id === '/(panel)' && navigating.from?.route.id === '/(panel)'
	);
	const loading = $derived(reloading.shown);

	// Successful sign-ins in the panel's ink, refused ones in the reserved
	// red: told apart by colour-blind readers too, and named in the legend.
	const signInSeries: Series<Day>[] = [
		{ label: 'Refused', color: 'var(--chart-refused)', value: (day) => day.failures },
		{ label: 'Signed in', color: 'var(--chart-signed-in)', value: (day) => day.sign_ins }
	];
	const newUserSeries: Series<Day>[] = [
		{ label: 'New accounts', color: 'var(--chart-signed-in)', value: (day) => day.new_users }
	];

	const totals = $derived({
		signIns: overview
			? overview.daily.reduce((sum, day) => sum + day.sign_ins + day.failures, 0)
			: 0,
		newUsers: overview ? overview.daily.reduce((sum, day) => sum + day.new_users, 0) : 0,
		methods: overview ? overview.methods.ways.reduce((sum, way) => sum + way.sign_ins, 0) : 0
	});

	const kpis = $derived.by(() => {
		if (!overview) return null;

		const counts = overview.counts;
		const now = overview.sign_ins;
		const before = overview.previous.sign_ins;
		const refused = now.failed + now.blocked;
		const rate = successRate(now);

		return {
			signIns: {
				note: refused === 0 ? 'none refused' : `${count(refused)} refused`,
				delta: countDelta(now.succeeded, before.succeeded, 'up', data.days)
			},
			rate: {
				value: rate === null ? '—' : `${rate}%`,
				note:
					now.succeeded + refused === 0
						? 'no sign-ins yet'
						: `of ${countOf(now.succeeded + refused, 'attempt')}`,
				delta: rateDelta(rate, successRate(before), data.days),
				tone: (rate !== null && rate < 80 ? 'warning' : 'neutral') as 'warning' | 'neutral'
			},
			newUsers: {
				note: `${count(counts.users)} in total`,
				delta: countDelta(counts.new_users, overview.previous.new_users, 'up', data.days)
			},
			signedIn: {
				note: countOf(counts.live_sessions, 'live session')
			}
		};
	});

	const attention = $derived.by(() => {
		if (!overview) return [];
		const counts = overview.counts;
		const refused = overview.sign_ins.failed + overview.sign_ins.blocked;
		const users = can(admin, 'users.read') ? resolve('/(panel)/users') : undefined;

		return [
			{
				label: 'Refused sign-ins',
				detail: `wrong passwords and blocks, last ${data.days} days`,
				count: refused,
				icon: 'ri-error-warning-line' as const,
				tone: 'danger' as const,
				href: links.refused
			},
			{
				label: 'Locked administrators',
				detail: 'too many wrong passwords, waiting to retry',
				count: counts.locked_admins,
				icon: 'ri-lock-line' as const,
				tone: 'warning' as const,
				href: admin.is_super_admin ? resolve('/(panel)/admins') : undefined
			},
			{
				label: 'Blocked accounts',
				detail: 'frozen until an administrator lifts it',
				count: counts.blocked_users,
				icon: 'ri-forbid-line' as const,
				tone: 'neutral' as const,
				href: users
			},
			{
				label: 'Deletions waiting',
				detail: 'accounts deleted once their week is out',
				count: counts.deleting_users,
				icon: 'ri-delete-bin-line' as const,
				tone: 'warning' as const,
				href: users
			}
		];
	});

	const inventory = $derived.by(() => {
		if (!overview) return [];
		const counts = overview.counts;

		return [
			{
				label: 'Users',
				value: counts.users,
				detail: `${count(counts.active_users)} active`,
				icon: 'ri-group-line' as const,
				href: can(admin, 'users.read') ? resolve('/(panel)/users') : undefined
			},
			{
				label: 'Applications',
				value: counts.applications,
				detail: `${count(counts.enabled_applications)} enabled`,
				icon: 'ri-apps-line' as const,
				href: canAnywhere(admin, 'applications.read') ? resolve('/(panel)/applications') : undefined
			},
			{
				label: 'APIs',
				value: counts.apis,
				detail: countOf(counts.api_scopes, 'scope'),
				icon: 'ri-code-box-line' as const,
				href: can(admin, 'apis.read') ? resolve('/(panel)/apis') : undefined
			},
			{
				label: 'Roles',
				value: counts.user_roles,
				icon: 'ri-shield-user-line' as const,
				href: canAnywhere(admin, 'applications.read') ? resolve('/(panel)/roles') : undefined
			},
			{
				label: 'Administrators',
				value: counts.admins,
				detail: `${count(counts.active_sessions)} signed in`,
				icon: 'ri-admin-line' as const,
				href: admin.is_super_admin ? resolve('/(panel)/admins') : undefined
			}
		];
	});
</script>

<svelte:head>
	<title>{pageTitle('Activity')}</title>
</svelte:head>

<div class="page">
	<PageHeader
		title="Activity"
		description={overview
			? `Who signs in, how, and what needs you, over the last ${data.days} days. Every number opens what is behind it.`
			: undefined}
	>
		{#snippet secondary()}
			<IconButton
				icon="ri-refresh-line"
				label="Refresh"
				onclick={refresh}
				loading={refreshing}
				disabled={refreshing}
			/>
		{/snippet}

		{#snippet actions()}
			{#if overview}
				<SegmentedControl
					fit="hug"
					label="Range"
					options={ranges}
					value={`${data.days}`}
					onchange={pick}
				/>
				<span class="logs">
					<Button icon="ri-file-list-3-line" href={resolve('/(panel)/logs')} variant="outline">
						Logs
					</Button>
				</span>
			{/if}
		{/snippet}
	</PageHeader>

	{#if overview && kpis}
		{@const counts = overview.counts}
		<section class="stats" aria-label="This period at a glance" aria-busy={loading}>
			<StatCard
				label="Sign-ins"
				value={overview.sign_ins.succeeded}
				icon="ri-login-circle-line"
				note={kpis.signIns.note}
				delta={kpis.signIns.delta}
				href={links.access}
				{loading}
			/>
			<StatCard
				label="Success rate"
				value={kpis.rate.value}
				icon="ri-shield-check-line"
				note={kpis.rate.note}
				delta={kpis.rate.delta}
				tone={kpis.rate.tone}
				href={links.refused}
				{loading}
			/>
			<StatCard
				label="New accounts"
				value={counts.new_users}
				icon="ri-user-add-line"
				note={kpis.newUsers.note}
				delta={kpis.newUsers.delta}
				href={can(admin, 'users.read') ? resolve('/(panel)/users') : undefined}
				{loading}
			/>
			<StatCard
				label="Signed in now"
				value={counts.signed_in}
				icon="ri-user-follow-line"
				note={kpis.signedIn.note}
				href={can(admin, 'users.read') ? resolve('/(panel)/sessions') : undefined}
				{loading}
			/>
		</section>

		<div class="row wide">
			<Panel
				title="Sign-ins"
				description="Each day's, refused ones at the base"
				icon="ri-bar-chart-box-line"
			>
				{#snippet meta()}
					<Badge size="sm">{countOf(totals.signIns, 'attempt')}</Badge>
				{/snippet}
				<Loadable {loading}>
					{#snippet skeleton()}<ChartSkeleton columns={Math.min(data.days, 14)} />{/snippet}
					{#if totals.signIns === 0}
						<EmptyState icon="ri-bar-chart-box-line" title="No sign-ins in these days">
							Every sign-in, let in or refused, is counted here day by day.
						</EmptyState>
					{:else}
						<DailyChart
							days={overview.daily}
							series={signInSeries}
							noun="sign-in"
							label="Sign-ins per day"
							href={links.day}
						/>
					{/if}
				</Loadable>
			</Panel>

			<Panel title="Outcomes" description="Why sign-ins were refused" icon="ri-shield-check-line">
				<Loadable {loading}>
					{#if overview.sign_ins.succeeded + overview.sign_ins.failed + overview.sign_ins.blocked === 0}
						<EmptyState icon="ri-shield-check-line" title="No sign-ins in these days">
							Each one is counted here, let in or refused.
						</EmptyState>
					{:else}
						<SignInHealth
							signIns={overview.sign_ins}
							locked={counts.locked_admins}
							hrefs={{ succeeded: links.access, failed: links.refused, blocked: links.refused }}
						/>
					{/if}
				</Loadable>
			</Panel>
		</div>

		<div class="row thirds">
			<Panel
				title="How people sign in"
				description="The way in each sign-in used"
				icon="ri-key-2-line"
			>
				<Loadable {loading} lines={5}>
					{#if totals.methods === 0}
						<EmptyState icon="ri-key-2-line" title="No one signed in to an application">
							Passwords, codes, passkeys and social sign-ins are counted here; administrators
							signing in to this panel are not.
						</EmptyState>
					{:else}
						<SignInMethods methods={overview.methods} />
					{/if}
				</Loadable>
			</Panel>

			<Panel title="New accounts" description="Registered or made each day" icon="ri-user-add-line">
				{#snippet meta()}
					<Badge size="sm">{count(totals.newUsers)}</Badge>
				{/snippet}
				<Loadable {loading}>
					{#snippet skeleton()}<ChartSkeleton
							height={168}
							columns={Math.min(data.days, 14)}
						/>{/snippet}
					{#if totals.newUsers === 0}
						<EmptyState icon="ri-user-add-line" title="No new accounts">
							Accounts people register, and those made here, are counted by day.
						</EmptyState>
					{:else}
						<DailyChart
							days={overview.daily}
							series={newUserSeries}
							noun="new account"
							label="New accounts per day"
							height={168}
						/>
					{/if}
				</Loadable>
			</Panel>

			<Panel title="Needs attention" icon="ri-alarm-warning-line" flush>
				<Loadable {loading} padded><NeedsAttention items={attention} /></Loadable>
			</Panel>
		</div>

		<div class="row wide">
			<Panel title="Recent activity" icon="ri-history-line" flush>
				{#snippet meta()}
					<Button href={resolve('/(panel)/logs')} variant="ghost">View all</Button>
				{/snippet}
				<Loadable {loading} lines={8} padded><ActivityFeed events={overview.activity} /></Loadable>
			</Panel>

			<div class="side">
				<Panel title="This installation" icon="ri-database-2-line">
					<Loadable {loading} lines={5}><Inventory items={inventory} /></Loadable>
				</Panel>

				<Panel title="Most active administrators" icon="ri-user-star-line" flush>
					<Loadable {loading} lines={3} padded
						><TopActors actors={overview.top_actors} href={links.actor} /></Loadable
					>
				</Panel>

				<Panel title="Your sessions" icon="ri-computer-line" flush>
					<Loadable {loading} padded><SessionList sessions={data.sessions} limit={4} /></Loadable>
				</Panel>
			</div>
		</div>
	{:else}
		<div class="narrow">
			<Panel title="Your sessions" icon="ri-computer-line" flush>
				<SessionList sessions={data.sessions} limit={8} />
			</Panel>

			<Note>
				Your roles do not include reading activity, so the numbers and the log are not shown here.
			</Note>
		</div>
	{/if}
</div>

<style>
	.page {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
	}

	.stats {
		display: grid;
		grid-template-columns: repeat(4, minmax(0, 1fr));
		gap: var(--space-3);
	}

	.row {
		display: grid;
		align-items: stretch;
		gap: var(--space-4);
	}

	.wide {
		grid-template-columns: minmax(0, 1.7fr) minmax(0, 1fr);
	}

	.thirds {
		grid-template-columns: repeat(3, minmax(0, 1fr));
	}

	.side {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
		min-width: 0;
	}

	.narrow {
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
		max-width: 32rem;
	}

	@media (max-width: 80rem) {
		.thirds {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}

		.thirds > :global(:last-child) {
			grid-column: 1 / -1;
		}
	}

	@media (max-width: 64rem) {
		.wide,
		.thirds {
			grid-template-columns: minmax(0, 1fr);
		}

		.stats {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
	}

	/* The menu and the list below open the logs too. */
	@media (max-width: 34rem) {
		.logs {
			display: none;
		}

		.row,
		.side,
		.page,
		.stats {
			gap: var(--space-3);
		}
	}
</style>
