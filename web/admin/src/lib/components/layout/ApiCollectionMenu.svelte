<script lang="ts">
	import { collectionUrl, type CollectionFormat } from '#lib/api/index.js';
	import { DropdownMenu, MenuItem } from '#lib/components/ui/index.js';

	function download(format: CollectionFormat) {
		const link = document.createElement('a');
		link.href = collectionUrl(format);
		link.download = '';
		link.click();
	}
</script>

<DropdownMenu label="Export API collection" width="18rem">
	{#snippet trigger()}
		<i class="ri-code-s-slash-line" aria-hidden="true"></i>
	{/snippet}

	<MenuItem
		value="postman"
		icon="ri-send-plane-line"
		label="Postman"
		description="Collection v2.1, one JSON file"
		onSelect={() => download('postman')}
	/>
	<MenuItem
		value="bruno"
		icon="ri-folder-zip-line"
		label="Bruno"
		description="Collection folder, zipped"
		onSelect={() => download('bruno')}
	/>
</DropdownMenu>
