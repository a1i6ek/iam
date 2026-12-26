<script lang="ts">
	import type { ApplicationProfile } from '#lib/api/index.js';
	import { Thumb } from '#lib/components/ui/index.js';
	import { profiles } from './applications';

	type Props = {
		application: { profile: ApplicationProfile; logo_url?: string };
		size?: 'xs' | 'sm' | 'md' | 'lg';
	};

	let { application, size = 'xs' }: Props = $props();
</script>

<Thumb src={application.logo_url || undefined} icon={profiles[application.profile].icon} {size} />
