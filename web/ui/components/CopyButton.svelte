<script lang="ts">
	import { useLabels } from '../lib/labels';
	import IconButton from './IconButton.svelte';

	type Props = {
		value: string;
		/** What is copied: "Copy client ID". */
		label?: string;
	};

	let { value, label = '' }: Props = $props();

	const labels = useLabels();

	let copied = $state(false);
	let timer: ReturnType<typeof setTimeout>;

	async function copy() {
		await navigator.clipboard.writeText(value);

		copied = true;
		clearTimeout(timer);
		timer = setTimeout(() => (copied = false), 1500);
	}
</script>

<IconButton
	icon={copied ? 'ri-check-line' : 'ri-file-copy-line'}
	label={copied ? labels.copied : `${labels.copy} ${label}`.trim()}
	size="sm"
	placement="top"
	onclick={copy}
/>
