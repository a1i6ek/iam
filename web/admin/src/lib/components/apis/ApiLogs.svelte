<script lang="ts">
	import { createQuery } from '@tanstack/svelte-query';
	import type { API, APILogEntry } from '#lib/api/index.js';
	import ChangeLog from '#lib/components/activity/ChangeLog.svelte';
	import { apiLogsOptions } from '#lib/query/index.js';

	type Props = {
		api: API;
	};

	let { api }: Props = $props();

	const logs = createQuery(() => apiLogsOptions(api.id));

	const actions: Record<string, { label: string; tone: 'neutral' | 'success' | 'danger' }> = {
		'api.created': { label: 'API created', tone: 'success' },
		'api.updated': { label: 'API updated', tone: 'neutral' },
		'api.deleted': { label: 'API deleted', tone: 'danger' },
		'api.introspectors_updated': { label: 'Introspection changed', tone: 'neutral' },
		'application.api_authorized': { label: 'Access granted', tone: 'success' },
		'application.api_revoked': { label: 'Access revoked', tone: 'danger' }
	};

	function describe(entry: APILogEntry): string {
		const application = entry.metadata?.application;

		if (entry.action === 'application.api_authorized' && typeof application === 'string') {
			return `${application} may request tokens, or had its scopes changed`;
		}
		if (entry.action === 'application.api_revoked' && typeof application === 'string') {
			return `${application} may no longer request tokens`;
		}
		const introspectors = entry.metadata?.introspectors;
		if (entry.action === 'api.introspectors_updated' && typeof introspectors === 'number') {
			return introspectors === 1
				? 'One application may introspect its tokens'
				: `${introspectors === 0 ? 'No' : introspectors} applications may introspect its tokens`;
		}

		return '';
	}
</script>

<ChangeLog
	about="Changes to this API and to which applications may use it, newest first. Token requests are not recorded one by one."
	{logs}
	labelOf={(action) => actions[action] ?? { label: action, tone: 'neutral' }}
	detailOf={describe}
	empty="Nothing has happened to this API yet."
/>
