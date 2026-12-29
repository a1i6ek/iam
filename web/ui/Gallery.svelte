<script lang="ts">
	import {
		Alert,
		Avatar,
		Badge,
		BrandLogo,
		Button,
		Calendar,
		Card,
		Cell,
		CellCode,
		CellCount,
		CellEmpty,
		CellTags,
		CellText,
		Checkbox,
		Code,
		ConfirmDialog,
		CopyButton,
		DangerZone,
		DataTable,
		DatePicker,
		DetailHeader,
		Disclosure,
		Drawer,
		EmptyState,
		Fact,
		Facts,
		FieldGrid,
		FilterChip,
		FormSection,
		FullscreenDialog,
		HeaderSearch,
		IconButton,
		Kbd,
		List,
		ListItem,
		Loadable,
		Menu,
		ModalPage,
		MultiSelect,
		Note,
		PageHeader,
		Panel,
		PasswordField,
		Progress,
		Radio,
		SaveBar,
		SearchInput,
		SegmentedControl,
		SelectionBar,
		SearchButton,
		SearchDialog,
		SideNav,
		Select,
		ShowMore,
		Skeleton,
		Spinner,
		Stack,
		StatCard,
		Switch,
		SwitchField,
		Tabs,
		Textarea,
		ThemeToggle,
		TextField,
		Thumb,
		Toolbar,
		Tooltip,
		notify,
		type SideNavGroup,
		type ColorPalette,
		type Column,
		type Size,
		type Variant
	} from './index';

	type Fruit = { id: string; name: string; colour: string; stock: number; uses: string[] };

	let loading = $state(false);
	let starred = $state(true);
	let folded = $state<string[]>([]);
	let searching = $state(false);

	function load() {
		loading = true;
		setTimeout(() => (loading = false), 1500);
	}

	const menu: SideNavGroup[] = [
		{
			id: 'shop',
			label: 'Shop',
			items: [
				{
					href: '#orders',
					label: 'Orders',
					icon: 'ri-shopping-bag-line',
					currentIcon: 'ri-shopping-bag-fill',
					current: true
				},
				{ href: '#fruit', label: 'Fruit', icon: 'ri-plant-line' }
			]
		},
		{
			id: 'people',
			label: 'People',
			items: [{ href: '#staff', label: 'Staff', icon: 'ri-group-line' }]
		}
	];

	const variants: Variant[] = ['solid', 'soft', 'outline', 'ghost'];
	const palettes: ColorPalette[] = ['neutral', 'success', 'warning', 'danger', 'info'];
	const sizes: Size[] = ['sm', 'md', 'lg'];

	const fruit: Fruit[] = [
		{ id: 'apple', name: 'Apple', colour: 'Red', stock: 12, uses: ['Pie', 'Juice', 'Cider'] },
		{ id: 'banana', name: 'Banana', colour: 'Yellow', stock: 4, uses: ['Cake'] },
		{ id: 'plum', name: 'Plum', colour: 'Purple', stock: 0, uses: [] }
	];
	const options = fruit.map((one) => ({ value: one.id, label: one.name, description: one.colour }));
	const columns: Column<Fruit>[] = [
		{ key: 'name', label: 'Fruit', grow: true, cell: nameCell },
		{ key: 'uses', label: 'Uses', cell: usesCell },
		{ key: 'code', label: 'Code', cell: codeCell },
		{ key: 'sold', label: 'Last sold', cell: soldCell },
		{ key: 'stock', label: 'In stock', align: 'end', cell: stockCell }
	];

	const findFruit = (query: string) =>
		fruit
			.filter((one) => one.name.toLowerCase().includes(query.trim().toLowerCase()))
			.map((one) => ({ title: one.name, where: one.colour, icon: 'ri-plant-line' as const }));

	let text = $state('');
	let password = $state('');
	let search = $state('');
	let one = $state('apple');
	let many = $state(['apple', 'plum']);
	let day = $state('2026-12-27');
	let ticked = $state<boolean | 'indeterminate'>('indeterminate');
	let on = $state(true);
	let range = $state('week');
	let tab = $state('first');
	let selected = $state<string[]>([]);
	let open = $state<'modal' | 'confirm' | 'drawer' | 'full' | null>(null);
</script>

{#snippet nameCell(row: Fruit)}<CellText title={row.name} detail={row.colour} />{/snippet}
{#snippet usesCell(row: Fruit)}<CellTags tags={row.uses} />{/snippet}
{#snippet codeCell(row: Fruit)}<CellCode value={row.id} label="{row.name}'s code" />{/snippet}
{#snippet soldCell()}<CellEmpty label="Never" />{/snippet}
{#snippet stockCell(row: Fruit)}<CellCount count={row.stock} href="#stock" />{/snippet}

<!-- Every component, in one page: what to look at after changing one. The
     admin panel shows it at /design, in development only. -->
<div class="gallery" data-ground="page">
	<PageHeader
		title="Design system"
		description="Every component of web/ui. Change one there, run make ui, and look here."
	>
		{#snippet secondary()}<IconButton icon="ri-refresh-line" label="Refresh" />{/snippet}
		{#snippet actions()}<Button variant="solid">Main action</Button>{/snippet}
	</PageHeader>

	<Panel title="Header" description="BrandLogo, HeaderSearch, ThemeToggle">
		<div class="row">
			<BrandLogo />
			<div class="search">
				<HeaderSearch
					label="Search fruit"
					placeholder="Search fruit"
					empty="No such fruit."
					search={findFruit}
					onselect={(match) => notify.success(match.title)}
				/>
			</div>
			<ThemeToggle onchoose={() => {}} />
		</div>
	</Panel>

	<Panel
		title="Buttons"
		description="Button and IconButton: one size, one look, with words or without"
	>
		{#each palettes as palette (palette)}
			<div class="row">
				{#each variants as variant (variant)}
					<Button {variant} colorPalette={palette} icon="ri-add-line">{variant}</Button>
					<IconButton {variant} colorPalette={palette} icon="ri-add-line" label={variant} />
				{/each}
			</div>
		{/each}
		{#each sizes as size (size)}
			<div class="row">
				<Button {size}>{size}</Button>
				<Button {size} icon="ri-add-line">Before</Button>
				<Button {size} iconAfter="ri-arrow-right-line">After</Button>
				<Button {size} {loading} icon="ri-save-line" onclick={load}>Press me</Button>
				<Button {size} disabled>Disabled</Button>
				<IconButton {size} icon="ri-settings-3-line" label="Settings" />
				<IconButton {size} icon="ri-close-line" label="Close" variant="soft" rounded />
				<IconButton
					{size}
					icon="ri-save-line"
					label="Save"
					variant="solid"
					{loading}
					onclick={load}
				/>
				<IconButton
					{size}
					icon={starred ? 'ri-star-fill' : 'ri-star-line'}
					label="Star"
					pressed={starred}
					onclick={() => (starred = !starred)}
				/>
			</div>
		{/each}
		<div class="row">
			<Button href="#top" iconAfter="ri-arrow-right-up-line">A link</Button>
			<Button variant="link">In a sentence</Button>
			<CopyButton value="copied" label="text" />
			<Menu
				label="More"
				icon="ri-more-line"
				items={[
					{ label: 'Rename', icon: 'ri-edit-line', onselect: () => notify.success('Renamed') },
					{ separator: true },
					{ label: 'Delete', icon: 'ri-delete-bin-line', danger: true, onselect: () => {} }
				]}
			/>
		</div>
	</Panel>

	<Panel
		title="Side menu"
		description="SearchButton over SideNav, whole and folded to its icons; SearchDialog"
	>
		<div class="menus">
			{#each [false, true] as mini (mini)}
				<div class:mini>
					<SearchButton label="Search" {mini} onclick={() => (searching = true)} />
					<SideNav
						label={mini ? 'Folded menu' : 'Menu'}
						{mini}
						groups={menu.map((group) => ({ ...group, closed: folded.includes(group.id) }))}
						ontoggle={(id) =>
							(folded = folded.includes(id) ? folded.filter((one) => one !== id) : [...folded, id])}
					/>
				</div>
			{/each}
		</div>
		<SearchDialog
			bind:open={searching}
			label="Search fruit"
			placeholder="Search fruit"
			empty="No such fruit."
			search={findFruit}
			onselect={(match) => notify.success(match.title)}
		/>
	</Panel>

	<Panel title="Fields" description="TextField, PasswordField, Select, DatePicker and the rest">
		<FieldGrid>
			<TextField label="Text" bind:value={text} placeholder="Type here" hint="What it is for." />
			<TextField label="Wrong" value="ada@" error="This is not an address." required />
			<TextField label="Read only" value="01a2b7fa" readonly copyable />
			<PasswordField label="Password" bind:value={password} />
			<Select label="One" bind:value={one} {options} />
			<MultiSelect label="Many" bind:value={many} {options} clearable />
			<DatePicker label="Day" bind:value={day} clearable />
			<TextField label="Disabled" value="Nothing to do" disabled />
		</FieldGrid>
		<Textarea label="Long text" value="" rows={3} />
		<Toolbar>
			<SearchInput label="Search" placeholder="Search" bind:value={search} />
			<Select look="inline" label="Kind" bind:value={one} {options} />
			<SegmentedControl
				fit="hug"
				label="Range"
				bind:value={range}
				options={[
					{ value: 'day', label: 'Day' },
					{ value: 'week', label: 'Week' },
					{ value: 'month', label: 'Month' }
				]}
			/>
			<FilterChip title="Clear the filter" onclear={() => notify.success('Cleared')}
				>Ripe</FilterChip
			>
		</Toolbar>
	</Panel>

	<Panel title="Choices" description="Checkbox, Radio, Switch, SwitchField, Calendar">
		<div class="row">
			<Checkbox label="Some of them" checked={ticked} onchange={(next) => (ticked = next)} />
			<Radio name="fruit" bind:group={one} value="apple" label="Apple" />
			<Radio name="fruit" bind:group={one} value="plum" label="Plum" />
			<Switch label="On" bind:checked={on} />
		</div>
		<SwitchField label="A setting" description="What it changes." bind:checked={on} />
		<SwitchField label="Another" description="Not to be changed." checked={false} disabled />
		<Card><Calendar value={day} onchange={(next) => (day = next)} /></Card>
	</Panel>

	<Panel title="Dialogs" description="ModalPage, ConfirmDialog, Drawer, FullscreenDialog, toasts">
		<div class="row">
			<Button onclick={() => (open = 'modal')}>Modal page</Button>
			<Button onclick={() => (open = 'confirm')}>Confirm</Button>
			<Button onclick={() => (open = 'drawer')}>Drawer</Button>
			<Button onclick={() => (open = 'full')}>Full screen</Button>
			<Button onclick={() => notify.success('Saved')}>Toast</Button>
			<Button onclick={() => notify.error('It could not be saved')}>Failed toast</Button>
			<Tooltip label="A few words more"><Button>Tooltip</Button></Tooltip>
		</div>
	</Panel>

	<Panel title="Messages" description="Alert, Note, Badge, Progress, Skeleton, Spinner">
		{#each ['info', 'success', 'warning', 'danger'] as const as tone (tone)}
			<Alert {tone}>Something the reader should know.</Alert>
		{/each}
		<Note>A remark under what it is about.</Note>
		<div class="row">
			{#each palettes as tone (tone)}<Badge {tone}>{tone}</Badge>{/each}
			{#each palettes as tone (tone)}<Badge {tone} size="sm" dot>{tone}</Badge>{/each}
		</div>
		<Progress value={64} label="64% done" />
		<Skeleton lines={3} />
		<Loadable {loading} lines={2}>
			<p>Loaded again in place: “Press me” above does it.</p>
			<p>It keeps its room meanwhile.</p>
		</Loadable>
		<Spinner />
	</Panel>

	<div class="stats">
		<StatCard label="Sign-ins" value={1204} icon="ri-login-circle-line" note="this week" />
		<StatCard label="Refused" value="2%" icon="ri-shield-line" tone="danger" href="#top" />
		<StatCard label="Loading" value={0} icon="ri-time-line" loading />
	</div>

	<Panel title="Lists" description="List, ListItem, Cell, Avatar, Thumb" flush>
		<List look="flush">
			<ListItem icon="ri-computer-line" title="With an icon" description="And a remark" />
			<ListItem href="#top" title="A link" description="With an avatar">
				{#snippet lead()}<Avatar />{/snippet}
				{#snippet end()}<Badge size="sm">3</Badge>{/snippet}
			</ListItem>
			<ListItem title="A thumb">
				{#snippet lead()}<Thumb name="Orders" tone="accent" />{/snippet}
			</ListItem>
		</List>
		<Cell icon="ri-mail-line" label="Email">ada@example.com</Cell>
	</Panel>

	<DataTable
		{columns}
		rows={fruit}
		empty="No fruit."
		{selected}
		onselect={(ids) => (selected = ids)}
		onopen={() => (open = 'drawer')}
		label={(row) => `Open ${row.name}`}
	/>
	<SelectionBar
		count={selected.length}
		noun="fruit"
		plural="fruits"
		onreset={() => (selected = [])}
	>
		<Button colorPalette="danger" icon="ri-delete-bin-line">Delete</Button>
	</SelectionBar>
	<DataTable {columns} rows={[]} empty="No fruit yet." emptyHint="What is added shows here." />
	<ShowMore onclick={() => {}} shown={3} total={9} />

	<DetailHeader
		trail={[{ label: 'Things', href: '#top' }]}
		title="A thing"
		identifier={{ value: '01a2b7fa', label: 'id' }}
	>
		{#snippet mark()}<Thumb icon="ri-code-box-line" size="lg" />{/snippet}
		{#snippet tags()}<Badge tone="success" size="sm" dot>Enabled</Badge>{/snippet}
	</DetailHeader>

	<Tabs
		label="Tabs"
		bind:value={tab}
		tabs={[
			{ value: 'first', label: 'First', icon: 'ri-home-line' },
			{ value: 'second', label: 'Second', icon: 'ri-user-line' }
		]}
	>
		{#snippet panel(shown)}
			<Stack>
				<FormSection title="A form section" description="The {shown} tab." icon="ri-edit-line">
					<TextField label="Name" value="" />
				</FormSection>
				<Disclosure title="Advanced" description="Opened when needed">
					<p>Press <Kbd>/</Kbd> to search, or read <Code>README.md</Code>.</p>
				</Disclosure>
				<Facts title="Facts">
					<Fact label="Made">27 Dec 2026</Fact>
					<Fact label="Kind">Web</Fact>
				</Facts>
				<DangerZone
					title="Delete this thing"
					description="It cannot be brought back."
					label="Delete"
					onclick={() => (open = 'confirm')}
				/>
				<SaveBar ondiscard={() => notify.success('Discarded')} />
				<Card>
					<EmptyState icon="ri-inbox-line" title="Nothing here"
						>What is added shows here.</EmptyState
					>
				</Card>
			</Stack>
		{/snippet}
	</Tabs>
</div>

<ModalPage bind:open={() => open === 'modal', () => (open = null)} title="A modal page">
	<p>A centred page; a sheet from below on a phone.</p>
	{#snippet footer()}<Button variant="solid" onclick={() => (open = null)}>Done</Button>{/snippet}
</ModalPage>

<ConfirmDialog
	bind:open={() => open === 'confirm', () => (open = null)}
	title="Delete it?"
	description="It cannot be brought back."
	tone="danger"
	confirmLabel="Delete"
	onconfirm={() => (open = null)}
/>

<Drawer
	bind:open={() => open === 'drawer', () => (open = null)}
	title="A drawer"
	subtitle="Beside the page"
>
	<p>What one row holds.</p>
</Drawer>

<FullscreenDialog bind:open={() => open === 'full', () => (open = null)} title="A full-screen form">
	<FormSection title="About it" description="A long form in sections.">
		<TextField label="Name" value="" />
	</FormSection>
</FullscreenDialog>

<style>
	.menus {
		display: flex;
		gap: var(--space-5);
		height: 16rem;
	}

	.menus > div {
		width: 15.5rem;
	}

	.menus > .mini {
		width: 62px;
	}

	.gallery {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
		max-width: 64rem;
		margin: 0 auto;
		padding: var(--space-5) var(--space-4);
	}

	.row {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2) var(--space-3);
	}

	.search {
		width: 20rem;
	}

	.stats {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(12rem, 1fr));
		gap: var(--space-3);
	}
</style>
