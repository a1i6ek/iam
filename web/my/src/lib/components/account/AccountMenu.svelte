<script lang="ts">
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { signOut as endSession, type User } from '#lib/api/index.js';
	import { useTranslator } from '#lib/i18n/index.js';
	import { displayName, identifierOf } from '#lib/utils/format.js';
	import { Avatar, Button, Menu, type MenuItem } from '../ui/index.js';
	import ModalPage from '../ui/ModalPage.svelte';

	let { user }: { user: User } = $props();

	const t = useTranslator();

	let signingOut = $state(false);
	let confirming = $state(false);

	const name = $derived(displayName(user));
	const identifier = $derived(identifierOf(user));

	/** Ends the session here, then at the issuer, which comes back to the account and so to its
	    sign-in. A full navigation: nothing of the account stays on screen. */
	async function signOut() {
		signingOut = true;
		let location = '/';
		try {
			location = await endSession();
		} finally {
			window.location.replace(location);
		}
	}

	const items = $derived<MenuItem[]>([
		{
			label: t('account.profile'),
			icon: 'ri-user-3-line',
			href: resolve(''),
			current: page.url.pathname === resolve('')
		},
		{
			label: t('account.security'),
			icon: 'ri-shield-check-line',
			href: resolve('security'),
			current: page.url.pathname === resolve('security')
		},
		{
			label: t('account.applications'),
			icon: 'ri-apps-2-line',
			href: resolve('applications'),
			current: page.url.pathname === resolve('applications')
		},
		{ separator: true },
		{
			label: t('action.sign_out'),
			icon: 'ri-logout-box-r-line',
			danger: true,
			disabled: signingOut,
			onselect: () => (confirming = true)
		}
	]);
</script>

<!-- Behind the avatar and its arrow, which turns while the menu is open:
     who is signed in, then the account's three pages and signing out,
     which asks first. -->
<div class="account">
	<Menu {items} label={t('account.menu')} busy={signingOut}>
		{#snippet button()}
			<Avatar {user} />
			<i class="ri-arrow-down-s-line arrow" aria-hidden="true"></i>
		{/snippet}

		{#snippet header()}
			<div class="who">
				<Avatar {user} size="lg" />
				<div class="lines">
					<span class="name" title={name}>{name}</span>
					{#if identifier && identifier !== name}<span class="identifier" title={identifier}
							>{identifier}</span
						>{/if}
				</div>
			</div>
		{/snippet}
	</Menu>
</div>

<ModalPage
	bind:open={confirming}
	title={t('account.sign_out_title')}
	closeLabel={t('action.cancel')}
>
	<p class="confirm">{t('account.sign_out_body')}</p>
	<div class="actions">
		<Button block colorPalette="danger" loading={signingOut} onclick={() => void signOut()}>
			{t('action.sign_out')}
		</Button>
		<Button block variant="soft" disabled={signingOut} onclick={() => (confirming = false)}>
			{t('action.cancel')}
		</Button>
	</div>
</ModalPage>

<style>
	.confirm {
		margin: 0 0 var(--space-4);
		color: var(--color-text-hint);
		font: var(--font-body);
	}

	.actions {
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
	}

	/* The avatar and the arrow in one rounded button, the arrow in the
	   header's quiet grey. */
	.account :global(.trigger) {
		height: auto;
		padding: var(--nudge-2) var(--space-1) var(--nudge-2) var(--nudge-2);
		border-radius: var(--radius-round);
	}

	/* Room for a name and an address beside the larger avatar. */
	.account :global(.list) {
		width: 19rem;
	}

	.arrow {
		display: flex;
		color: var(--vk-icon-secondary);
		font-size: var(--icon-lg);
		transition: rotate var(--speed);
	}

	.account :global(.menu[data-open] .arrow) {
		rotate: 180deg;
	}

	@media (prefers-reduced-motion: reduce) {
		.arrow {
			transition: none;
		}
	}

	.who {
		display: flex;
		align-items: center;
		gap: var(--space-3);
		min-width: 0;
	}

	.lines {
		display: flex;
		flex: 1;
		flex-direction: column;
		min-width: 0;
	}

	.name {
		overflow: hidden;
		color: var(--color-text);
		font: var(--font-heading-sm);
		white-space: nowrap;
		text-overflow: ellipsis;
	}

	.identifier {
		overflow: hidden;
		color: var(--color-text-hint);
		font: var(--font-caption);
		white-space: nowrap;
		text-overflow: ellipsis;
	}
</style>
