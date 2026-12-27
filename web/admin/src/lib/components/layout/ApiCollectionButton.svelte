<script lang="ts">
	import { collectionUrl } from '#lib/api/index.js';
	import { Button } from '#lib/components/ui/index.js';

	function download() {
		const link = document.createElement('a');
		link.href = collectionUrl('postman');
		link.download = '';
		link.click();
	}
</script>

<Button
	variant="ghost"
	size="sm"
	title="Download every endpoint as a Postman collection"
	onclick={download}
>
	<i class="ri-download-2-line" aria-hidden="true"></i>
	Postman
</Button>
