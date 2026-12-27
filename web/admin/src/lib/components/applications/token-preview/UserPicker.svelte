<script lang="ts">
	import { createQuery } from '@tanstack/svelte-query';
	import type { UserRecord } from '#lib/api/index.js';
	import { IconButton, Note, SearchInput } from '#lib/ui/index.js';
	import { userSearchOptions } from '#lib/query/index.js';

	type Props = {
		user: UserRecord | null;
		allowed: boolean;
	};

	let { user = $bindable(null), allowed }: Props = $props();

	let search = $state('');

	const users = createQuery(() => ({
		...userSearchOptions(search.trim()),
		enabled: allowed && user === null
	}));
</script>

<div class="field">
	<span class="label">User</span>
	{#if !allowed}
		<Note>Your roles do not include seeing users.</Note>
	{:else if user}
		<div class="picked">
			<i class="ri-user-line" aria-hidden="true"></i>
			<span>{user.email}</span>
			<IconButton
				icon="ri-close-line"
				label="Choose another user"
				size="sm"
				onclick={() => (user = null)}
			/>
		</div>
	{:else}
		<div class="user-search">
			<div class="search">
				<SearchInput
					id="token-preview-user-search"
					name="token-preview-user-search"
					label="Search users"
					placeholder="Search users by email or any field…"
					bind:value={search}
					loading={users.isFetching}
					onkeydown={(event) => event.key === 'Enter' && event.preventDefault()}
				/>
			</div>
			<ul class="results">
				{#each users.data ?? [] as found (found.id)}
					<li>
						<button type="button" onclick={() => (user = found)}>
							<i class="ri-user-line" style:font-size="15px" aria-hidden="true"></i>
							{found.email}
						</button>
					</li>
				{:else}
					<li class="muted">{users.isPending ? 'Searching…' : 'No users match this.'}</li>
				{/each}
			</ul>
		</div>
	{/if}
</div>

<style>
	.field {
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
	}

	.label {
		font: var(--font-heading-sm);
	}

	.muted {
		font: var(--font-body-sm);
		margin: 0;
		padding: var(--space-2);
		color: var(--color-text-hint);
	}

	.picked {
		font: var(--font-body);
		display: inline-flex;
		align-items: center;
		align-self: flex-start;
		gap: var(--space-2);
		padding: var(--nudge-2) var(--nudge-2) var(--nudge-2) var(--space-3);
		border: var(--vk-border-width) solid var(--color-border);
		border-radius: var(--radius-lg);
	}

	.user-search {
		overflow: hidden;
		border: var(--vk-border-width) solid var(--color-border);
		border-radius: var(--radius-box);
	}

	.search {
		display: flex;
		padding: var(--space-2);
		border-bottom: var(--vk-border-width) solid var(--color-border);
	}

	.results {
		margin: 0;
		padding: var(--space-1);
		list-style: none;
	}

	.results button {
		font: var(--font-body);
		display: flex;
		align-items: center;
		gap: var(--space-2);
		width: 100%;
		padding: var(--space-2);
		border: none;
		border-radius: var(--radius-lg);
		background: transparent;
		color: var(--color-text);
		text-align: left;
		cursor: pointer;
	}

	.results button:hover {
		background: var(--vk-hover);
	}
</style>
