<script lang="ts">
	import { useQueryClient } from '@tanstack/svelte-query';
	import { usersApi, type UserRecord } from '#lib/api/index.js';
	import { notify } from '#lib/components/common/index.js';
	import { Button, ConfirmDialog, FormSection, List, ListItem, Thumb } from '#lib/ui/index.js';
	import { keys } from '#lib/query/index.js';

	type Props = {
		user: UserRecord;
		editable: boolean;
		onreset: () => void;
	};

	let { user, editable, onreset }: Props = $props();

	const queryClient = useQueryClient();

	let confirming = $state(false);
	let resetting = $state(false);

	async function reset() {
		resetting = true;

		try {
			await usersApi.resetTwoStep(user.id);
			notify.success('Two-step verification reset');
			confirming = false;
			onreset();
			await queryClient.invalidateQueries({ queryKey: keys.users.all });
		} catch (err) {
			notify.error(err, 'Could not reset two-step verification');
		} finally {
			resetting = false;
		}
	}
</script>

<FormSection
	title="Two-step verification"
	description="The user turned it on themselves. Reset it only for someone who lost every device and recovery code."
>
	<List look="box" label="Two-step verification">
		<ListItem
			title="On"
			description="Asked for an authenticator code or a passkey at every sign-in."
		>
			{#snippet lead()}
				<Thumb icon="ri-shield-keyhole-line" />
			{/snippet}

			{#snippet end()}
				{#if editable}
					<Button variant="outline" colorPalette="danger" onclick={() => (confirming = true)}>
						Reset
					</Button>
				{/if}
			{/snippet}
		</ListItem>
	</List>
</FormSection>

<ConfirmDialog
	bind:open={confirming}
	title="Reset two-step verification?"
	description={`${user.email} will sign in with their password or other account alone, until they turn it on again. Their authenticator, passkeys and recovery codes are removed.`}
	icon="ri-shield-cross-line"
	confirmLabel="Reset"
	busy={resetting}
	onconfirm={reset}
/>
