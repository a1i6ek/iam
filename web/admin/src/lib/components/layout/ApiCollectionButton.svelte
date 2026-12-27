<script lang="ts">
	import { collectionUrl } from '#lib/api/index.js';
	import { Button } from '#lib/ui/index.js';

	function download() {
		const link = document.createElement('a');
		link.href = collectionUrl('postman');
		link.download = '';
		link.click();
	}
</script>

<div class="collection">
	<Button
		variant="ghost"
		icon="ri-download-2-line"
		title="Download every endpoint as a Postman collection"
		aria-label="Download the Postman collection"
		onclick={download}
	>
		Postman
	</Button>
</div>

<style>
	@media (max-width: 47.99rem) {
		.collection {
			display: none;
		}
	}
</style>
