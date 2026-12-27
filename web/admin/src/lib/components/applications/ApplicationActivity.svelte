<script module lang="ts">
	import type { APILogEntry } from '#lib/api/index.js';
	import { countOf } from '#lib/utils/format.js';

	export function detailOf(entry: APILogEntry): string {
		const meta = entry.metadata ?? {};
		switch (entry.action) {
			case 'application.api_authorized':
				return typeof meta.api === 'string' ? `May call ${meta.api}, or its scopes changed` : '';
			case 'application.api_revoked':
				return typeof meta.api === 'string' ? `May no longer call ${meta.api}` : '';
			case 'application.secret_rotated': {
				const seconds = Number(meta.overlap_seconds ?? 0);
				if (seconds <= 0) return 'The old secret stopped at once';
				const hours = Math.round(seconds / 3600);
				return `The old secret kept working for ${hours >= 24 ? countOf(Math.round(hours / 24), 'day') : countOf(hours, 'hour')}`;
			}
			case 'application.auth_method_changed':
				return typeof meta.from === 'string' && typeof meta.to === 'string'
					? `From ${meta.from} to ${meta.to}`
					: '';
			case 'application.keys_replaced':
				return meta.jwks_uri
					? 'Keys now fetched from its own address'
					: `${countOf(Number(meta.keys ?? 0), 'key')} registered`;
		}
		return '';
	}
</script>

<script lang="ts">
	import { createQuery } from '@tanstack/svelte-query';
	import type { Application } from '#lib/api/index.js';
	import { actionLabel } from '#lib/components/activity/actions.js';
	import ChangeLog from '#lib/components/activity/ChangeLog.svelte';
	import { applicationLogsOptions } from '#lib/query/index.js';
	import LogoutDeliveries from './LogoutDeliveries.svelte';

	let { application }: { application: Application } = $props();

	const logs = createQuery(() => applicationLogsOptions(application.id));
</script>

<ChangeLog
	about="Changes to this application, its credentials and the APIs it may call, newest first. Each token request is not recorded one by one: the Overview says when it last got a token, and sign-ins are in the Activity page."
	{logs}
	labelOf={actionLabel}
	{detailOf}
	empty="Nothing has been changed since it was made."
/>

{#if application.profile !== 'machine'}
	<section class="logouts" aria-labelledby="logouts-title">
		<h2 id="logouts-title">Logout notices</h2>
		<LogoutDeliveries {application} />
	</section>
{/if}

<style>
	.logouts {
		margin-top: var(--space-6);
	}

	.logouts h2 {
		font: var(--font-heading-md);
		margin: 0 0 var(--space-3);
	}
</style>
