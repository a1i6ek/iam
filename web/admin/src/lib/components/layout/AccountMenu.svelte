<script lang="ts">
	import { goto, refreshAll } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { useQueryClient } from '@tanstack/svelte-query';
	import { adminApi, type Admin } from '#lib/api/index.js';
	import ProfileDialog from '#lib/components/profile/ProfileDialog.svelte';
	import RoleCodes from '#lib/components/profile/RoleCodes.svelte';
	import { Avatar, ConfirmDialog, Menu, type MenuItem } from '#lib/ui/index.js';

	let { admin }: { admin: Admin } = $props();

	const queryClient = useQueryClient();

	const name = $derived(admin.full_name.trim() || admin.email);

	let settingsOpen = $state(false);
	let confirmingSignOut = $state(false);
	let signingOut = $state(false);

	async function signOut() {
		signingOut = true;
		try {
			await adminApi.logout();
		} finally {
			// Whatever the server answered, nothing loaded for this
			// administrator is left for whoever signs in next.
			queryClient.clear();
			await refreshAll();
			await goto(resolve('/login'), { replace: true });
		}
	}

	const items: MenuItem[] = [
		{
			label: 'Account settings',
			icon: 'ri-user-settings-line',
			onselect: () => (settingsOpen = true)
		},
		{ separator: true },
		{
			label: 'Sign out',
			icon: 'ri-logout-box-r-line',
			danger: true,
			onselect: () => (confirmingSignOut = true)
		}
	];
</script>

<div class="account">
	<Menu {items} label="Account: {name}" busy={signingOut}>
		{#snippet button()}
			<Avatar src={admin.avatar_url} />
			<i class="ri-arrow-down-s-line arrow" aria-hidden="true"></i>
		{/snippet}

		{#snippet header()}
			<div class="who">
				<Avatar src={admin.avatar_url} size="lg" />
				<div class="lines">
					<strong title={name}>{name}</strong>
					{#if admin.email !== name}<span title={admin.email}>{admin.email}</span>{/if}
					<RoleCodes {admin} />
				</div>
			</div>
		{/snippet}
	</Menu>
</div>

<ProfileDialog {admin} bind:open={settingsOpen} />

<ConfirmDialog
	bind:open={confirmingSignOut}
	title="Sign out?"
	description="You will need to sign in again to manage the admin panel."
	tone="danger"
	icon="ri-logout-box-r-line"
	confirmLabel="Sign out"
	busy={signingOut}
	onconfirm={signOut}
/>

<style>
	.account :global(.trigger) {
		height: auto;
		padding: var(--nudge-2) var(--space-1) var(--nudge-2) var(--nudge-2);
		border-radius: var(--radius-round);
	}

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
		gap: var(--nudge-2);
		min-width: 0;
	}

	.lines strong,
	.lines > span {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.lines strong {
		font: var(--font-heading-sm);
	}

	.lines > span {
		color: var(--color-text-hint);
		font: var(--font-caption);
	}
</style>
