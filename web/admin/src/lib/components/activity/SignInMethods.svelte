<script lang="ts">
	import type { Overview, SignInWay } from '#lib/api/index.js';
	import type { IconName } from '#lib/components/ui/icon.js';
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

<div class="flex flex-col gap-4">
	<ul class="m-0 flex list-none flex-col gap-3 p-0" aria-label="Sign-ins by way in">
		{#each rows as row (row.method + row.provider)}
			<li class="flex flex-col gap-1.5">
				<div class="flex items-center gap-2 text-sm">
					<i class="{row.icon} text-muted-foreground text-base leading-none" aria-hidden="true"></i>
					<span class={['truncate', row.method === '' && 'text-muted-foreground']}>
						{row.label}
					</span>
					{#if row.detail}
						<span class="text-muted-foreground hidden truncate text-xs sm:inline">{row.detail}</span
						>
					{/if}
					<span class="ml-auto font-medium tabular-nums">{row.sign_ins.toLocaleString('en')}</span>
					<span class="text-muted-foreground w-10 text-right text-xs tabular-nums"
						>{row.share}%</span
					>
				</div>
				<div class="bg-muted h-1.5 overflow-hidden rounded-full" aria-hidden="true">
					<div
						class={[
							'h-full rounded-full transition-[width] duration-300',
							row.method === '' ? 'bg-muted-foreground/40' : 'bg-primary'
						]}
						style:width="{row.share}%"
					></div>
				</div>
			</li>
		{/each}
	</ul>

	<div class="bg-muted/50 flex items-center gap-3 rounded-lg px-3 py-2.5 text-sm">
		<i
			class="ri-shield-keyhole-line text-muted-foreground text-base leading-none"
			aria-hidden="true"
		></i>
		<span class="min-w-0 flex-1">
			<span class="font-medium tabular-nums">{twoStep}%</span>
			<span class="text-muted-foreground">
				met a second factor, {countOf(methods.two_step, 'sign-in')} of {total.toLocaleString(
					'en'
				)}</span
			>
		</span>
	</div>
</div>
