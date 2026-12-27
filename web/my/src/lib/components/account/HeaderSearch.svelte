<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { useTranslator } from '#lib/i18n/index.js';
	import { searchSettings, type SettingsMatch } from '#lib/search/settings.js';
	import { HeaderSearch } from '#lib/ui/index.js';

	const t = useTranslator();

	async function go(match: SettingsMatch) {
		const path = {
			'': resolve(''),
			security: resolve('security'),
			applications: resolve('applications')
		}[match.page];
		// eslint-disable-next-line svelte/no-navigation-without-resolve -- resolved, with a section
		await goto(match.section ? `${path}#${match.section}` : path);
	}
</script>

<HeaderSearch
	label={t('search.label')}
	placeholder={t('search.placeholder')}
	empty={t('search.empty')}
	search={(query) => searchSettings(query, t)}
	onselect={go}
/>
