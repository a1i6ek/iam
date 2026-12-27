<script lang="ts">
	import type { Language, LocaleApp } from '#lib/api/index.js';
	import { Badge, CellText, Code, type Column, DataTable, Tooltip } from '#lib/ui/index.js';

	type Props = {
		languages: Language[];
		apps: LocaleApp[];
		onOpen: (language: Language) => void;
		empty: string;
	};

	let { languages, apps, onOpen, empty }: Props = $props();

	type Row = Language & { id: string };

	const rows = $derived<Row[]>(languages.map((language) => ({ ...language, id: language.code })));

	const columns = $derived<Column<Language>[]>([
		{ key: 'language', label: 'Language', min: '14rem', grow: true, cell: languageCell },
		{ key: 'code', label: 'Code', min: '7rem', cell: codeCell },
		{
			key: 'translated',
			label: 'Translated',
			min: '18rem',
			cell: translatedCell
		},
		{ key: 'status', label: 'Status', min: '11rem', cell: statusCell }
	]);

	function appName(app: LocaleApp): string {
		return app === 'iam' ? 'Sign-in pages' : app;
	}
</script>

{#snippet languageCell(language: Language)}
	<CellText title={language.native_name} detail={language.name} lang={language.code} />
{/snippet}

{#snippet codeCell(language: Language)}
	<Code tone="quiet">{language.code}</Code>
{/snippet}

{#snippet translatedCell(language: Language)}
	<span class="bars">
		{#each apps as app (app)}
			{@const percent = language.coverage[app] ?? 0}
			{@const missing = language.missing[app] ?? 0}
			<Tooltip
				label={missing > 0 ? `${appName(app)} · ${missing} missing` : `${appName(app)} · Complete`}
			>
				<span class="bar">
					<span class="track">
						<span class="fill" class:whole={percent === 100} style:--filled="{percent}%"></span>
					</span>
					<span class="percent">{percent}%</span>
				</span>
			</Tooltip>
		{/each}
	</span>
{/snippet}

{#snippet statusCell(language: Language)}
	{#if language.is_default}
		<Badge size="sm" tone="info" dot>Default</Badge>
	{:else if language.is_enabled}
		<Badge size="sm" tone="success" dot>Offered</Badge>
	{:else}
		<Badge size="sm" dot>Off</Badge>
	{/if}
{/snippet}

<DataTable {columns} {rows} {empty} onopen={(row) => onOpen(row)} label={(row) => row.name} />

<style>
	.bars {
		display: flex;
		align-items: center;
		gap: var(--space-3);
	}

	.bar {
		display: inline-flex;
		align-items: center;
		gap: var(--space-2);
	}

	.track {
		display: block;
		width: 4.5rem;
		height: 6px;
		border-radius: var(--radius-round);
		background: var(--color-secondary-alt);
		overflow: hidden;
	}

	.fill {
		display: block;
		width: var(--filled);
		height: 100%;
		border-radius: inherit;
		background: var(--color-text-hint);
	}

	.fill.whole {
		background: var(--color-success);
	}

	.percent {
		font: var(--font-body-sm);
		color: var(--color-text-hint);
		font-variant-numeric: tabular-nums;
	}
</style>
