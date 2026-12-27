<script lang="ts">
	import type { Overview, SignInWay } from '#lib/api/index.js';
	import { Progress, type IconName } from '#lib/ui/index.js';
	import { countOf } from '#lib/utils/format.js';

	type Props = { methods: Overview['methods'] };

	let { methods }: Props = $props();

	const ways: Record<SignInWay['method'], { label: string; icon: IconName }> = {
		password: { label: 'Password', icon: 'ri-lock-password-line' },
		code: { label: 'One-time code', icon: 'ri-message-3-line' },
		passkey: { label: 'Passkey', icon: 'ri-fingerprint-line' },
		social: { label: 'Social sign-in', icon: 'ri-share-circle-line' },
		'': { label: 'Not recorded', icon: 'ri-question-line' }
	};

	const total = $derived(methods.ways.reduce((sum, way) => sum + way.sign_ins, 0));
	const share = (n: number) => (total === 0 ? 0 : Math.round((n / total) * 100));

	// The ways recorded first, by how many used them; those from before the
	// way was kept last, as a remark.
	const rows = $derived(
		[...methods.ways]
			.sort((a, b) => Number(a.method === '') - Number(b.method === '') || b.sign_ins - a.sign_ins)
			.map((way) => ({
				...way,
				label: way.method === 'social' ? way.name || way.provider : ways[way.method].label,
				detail: way.method === 'social' ? 'Social sign-in' : undefined,
				icon: ways[way.method].icon,
				share: share(way.sign_ins)
			}))
	);

	const twoStep = $derived(share(methods.two_step));
</script>

<div class="methods">
	<ul aria-label="Sign-ins by way in">
		{#each rows as row (row.method + row.provider)}
			<li class:unknown={row.method === ''}>
				<div class="line">
					<i class={row.icon} aria-hidden="true"></i>
					<span class="name">{row.label}</span>
					{#if row.detail}<span class="detail">{row.detail}</span>{/if}
					<span class="count">{row.sign_ins.toLocaleString('en')}</span>
					<span class="share">{row.share}%</span>
				</div>
				<Progress value={row.share} label="{row.label}: {row.share}% of sign-ins" />
			</li>
		{/each}
	</ul>

	<p class="second">
		<i class="ri-shield-keyhole-line" aria-hidden="true"></i>
		<span>
			<strong>{twoStep}%</strong>
			met a second factor, {countOf(methods.two_step, 'sign-in')} of {total.toLocaleString('en')}
		</span>
	</p>
</div>

<style>
	.methods,
	ul {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
	}

	ul {
		margin: 0;
		padding: 0;
		list-style: none;
	}

	li {
		display: flex;
		flex-direction: column;
		gap: var(--nudge-6);
	}

	.line {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		font: var(--font-body);
	}

	i {
		color: var(--vk-icon-secondary);
		font-size: var(--field-icon-sm);
	}

	.name {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.unknown .name,
	.detail,
	.share {
		color: var(--color-text-hint);
	}

	.detail,
	.share {
		font: var(--font-caption);
		white-space: nowrap;
	}

	.count {
		margin-left: auto;
		font-weight: var(--font-weight-medium);
		font-variant-numeric: tabular-nums;
	}

	.share {
		min-width: 2.25rem;
		text-align: right;
		font-variant-numeric: tabular-nums;
	}

	.second {
		display: flex;
		align-items: center;
		gap: var(--space-3);
		padding: var(--space-3);
		border-radius: var(--radius-lg);
		background: var(--color-well);
		color: var(--color-text-hint);
		font: var(--font-body-sm);
	}

	.second strong {
		color: var(--color-text);
	}
</style>
