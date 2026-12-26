<script lang="ts">
	import { page } from '$app/state';
	import { AuthShell, ErrorCard } from '#lib/components/layout/index.js';
	import type { LayoutData } from './$types';

	const data = $derived(page.data as LayoutData);
</script>

<AuthShell languages={data.languages} language={data.language}>
	<ErrorCard status={page.status} />
</AuthShell>
