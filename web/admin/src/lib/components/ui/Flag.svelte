<script lang="ts" module>
	// Each country's flag: flag-icons' SVGs (github.com/lipis/flag-icons,
	// MIT), the 4:3 set. Each is a file of its own, fetched only when shown:
	// never inlined, or every flag would ride in the page's script.
	const files = import.meta.glob<string>('/node_modules/flag-icons/flags/4x3/*.svg', {
		eager: true,
		query: '?url&no-inline',
		import: 'default'
	});
	const byCode = new Map(
		Object.entries(files).map(([path, url]) => [path.slice(path.lastIndexOf('/') + 1, -4), url])
	);
</script>

<script lang="ts">
	type Props = {
		/** An ISO 3166-1 alpha-2 code: KG, RU. */
		code: string;
	};

	let { code }: Props = $props();

	const src = $derived(byCode.get(code.toLowerCase()));
</script>

<!-- Beside the country's name, which says it: the flag itself says nothing more. -->
{#if src}
	<img class="flag" {src} alt="" width="20" height="15" loading="lazy" decoding="async" />
{:else}
	<span class="flag" aria-hidden="true"></span>
{/if}

<style>
	.flag {
		display: inline-block;
		flex: none;
		width: 1.25rem;
		height: 0.9375rem;
		border-radius: var(--radius-xs);

		/* A hairline, so white flags keep their edge on a white page. */
		outline: 1px solid var(--color-border);
		outline-offset: -1px;
		object-fit: cover;
		background: var(--color-border);
	}
</style>
