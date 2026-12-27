<script lang="ts">
	import type { Overview } from '#lib/api/index.js';
	import { Alert, Badge, List, ListItem } from '#lib/ui/index.js';

	type Props = {
		signIns: Overview['sign_ins'];
		locked: number;
		hrefs?: { succeeded?: string; failed?: string; blocked?: string };
	};

	let { signIns, locked, hrefs = {} }: Props = $props();

	const attempts = $derived(signIns.succeeded + signIns.failed + signIns.blocked);
	const rate = $derived(attempts === 0 ? null : Math.round((signIns.succeeded / attempts) * 100));

	const share = (value: number) => (attempts === 0 ? 0 : (value / attempts) * 100);

	const rows = $derived([
		{
			key: 'success' as const,
			label: 'Successful',
			value: signIns.succeeded,
			icon: 'ri-shield-check-line',
			href: hrefs.succeeded
		},
		{
			key: 'danger' as const,
			label: 'Wrong password',
			value: signIns.failed,
			icon: 'ri-error-warning-line',
			href: hrefs.failed
		},
		{
			key: 'warning' as const,
			label: 'Blocked account',
			value: signIns.blocked,
			icon: 'ri-lock-line',
			href: hrefs.blocked
		}
	]);
</script>

<div class="summary">
	<div>
		<span class="hint">Success rate</span>
		<strong>{rate === null ? '—' : `${rate}%`}</strong>
	</div>
	<Badge size="sm">{attempts.toLocaleString()} {attempts === 1 ? 'attempt' : 'attempts'}</Badge>
</div>

<div class="meter" aria-hidden="true">
	{#if attempts > 0}
		{#each rows as row (row.key)}
			{#if row.value > 0}
				<span class={row.key} style:width="{share(row.value)}%"></span>
			{/if}
		{/each}
	{/if}
</div>

<List look="box" label="Sign-in attempts">
	{#each rows as row (row.key)}
		<ListItem href={row.value > 0 ? row.href : undefined}>
			{#snippet lead()}<span class="icon"><i class={row.icon} aria-hidden="true"></i></span
				>{/snippet}
			<span class="name">{row.label}</span>
			{#snippet end()}
				<Badge size="sm" tone={row.value > 0 ? row.key : 'neutral'} dot
					>{row.value.toLocaleString()}</Badge
				>
			{/snippet}
		</ListItem>
	{/each}
</List>

{#if locked > 0}
	<div class="alert">
		<Alert tone="warning">
			<b>{locked} {locked === 1 ? 'administrator is' : 'administrators are'} locked out</b> after too
			many wrong passwords. The lock lifts on its own, or with a new password.
		</Alert>
	</div>
{/if}

<style>
	.summary {
		display: flex;
		align-items: flex-end;
		justify-content: space-between;
		gap: var(--space-2);
	}

	.summary div {
		display: flex;
		flex-direction: column;
	}

	.hint {
		font: var(--font-body-sm);
		color: var(--color-text-hint);
	}

	strong {
		font: var(--font-heading-xl);
		font-variant-numeric: tabular-nums;
	}

	.meter {
		display: flex;
		gap: var(--nudge-2);
		height: 6px;
		margin: var(--space-2) 0 var(--space-3);
		overflow: hidden;
		border-radius: var(--radius-lg);
		background: var(--color-secondary);
	}

	.meter .success {
		background: var(--color-success);
	}

	.meter .danger {
		background: var(--color-danger);
	}

	.meter .warning {
		background: var(--color-warning);
	}

	.icon {
		display: inline-flex;
		color: var(--color-text-hint);
	}

	.name {
		font: var(--font-body);
	}

	.alert {
		font: var(--font-body);
		margin-top: var(--space-3);
	}
</style>
