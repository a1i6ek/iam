<script lang="ts">
	import type { ProviderConnection, User } from '#lib/api/index.js';
	import { useTranslator } from '#lib/i18n/index.js';
	import { notify } from '#lib/state/toast.svelte.js';
	import { formatDate, timeAgo } from '#lib/utils/format.js';
	import { providerMark } from '#lib/utils/providers.js';
	import { Cell, Panel } from '../ui/index.js';

	type Props = {
		user: User;
		/** The accounts elsewhere that sign this one in. */
		connections?: ProviderConnection[];
		/** The organisation's, in which every date on these pages is shown. */
		timezone: string;
	};

	let { user, connections = [], timezone }: Props = $props();

	const t = useTranslator();

	/** The id is what support asks for: one press puts it on the clipboard. */
	async function copyId() {
		try {
			await navigator.clipboard.writeText(user.id);
			notify.success(t('profile.copied'));
		} catch {
			// No clipboard (an insecure origin, a refused permission): the id
			// is on screen to select by hand.
		}
	}
</script>

<Panel id="details" title={t('profile.details_title')} flush>
	<Cell icon="ri-calendar-line" label={t('profile.member_since')}>
		{formatDate(user.created_at, t, timezone)}
	</Cell>
	<Cell icon="ri-time-line" label={t('profile.last_sign_in')}>
		{user.last_login_at ? formatDate(user.last_login_at, t, timezone) : t('time.never')}
	</Cell>
	{#if connections.length > 0}
		<Cell icon="ri-links-line" label={t('profile.signs_in_with')}>
			<span class="providers">
				{#each connections as connection (connection.provider)}
					<span class="provider">
						<i class={providerMark(connection.kind)} aria-hidden="true"></i>
						<span>{connection.provider}</span>
						{#if connection.last_login_at}
							<span class="used">
								{t('profile.provider_used', { when: timeAgo(connection.last_login_at, t) })}
							</span>
						{/if}
					</span>
				{/each}
			</span>
		</Cell>
	{/if}
	<Cell icon="ri-fingerprint-line" label={t('profile.account_id')} after={copy}>
		<code>{user.id}</code>
	</Cell>
</Panel>

{#snippet copy()}
	<button
		type="button"
		class="control"
		data-size="md"
		data-variant="ghost"
		data-palette="neutral"
		data-icon
		aria-label={t('profile.copy_id')}
		title={t('profile.copy_id')}
		onclick={copyId}
	>
		<i class="ri-file-copy-line" aria-hidden="true"></i>
	</button>
{/snippet}

<style>
	.providers {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
	}

	.provider {
		display: inline-flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-1);
	}

	.used {
		color: var(--color-text-hint);
		font: var(--font-body-sm);
	}

	code {
		font-family: var(--font-family-mono);
		font-size: var(--font-size-sm);
	}
</style>
