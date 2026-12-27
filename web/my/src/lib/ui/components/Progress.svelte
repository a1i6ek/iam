<script lang="ts">
	type Props = {
		/** How far, 0 to 100. */
		value: number;
		label: string;
		tone?: 'accent' | 'success' | 'danger';
	};

	let { value, label, tone = 'accent' }: Props = $props();

	const shown = $derived(Math.min(Math.max(value, 0), 100));
</script>

<div
	class={['track', tone]}
	role="progressbar"
	aria-label={label}
	aria-valuenow={Math.round(shown)}
	aria-valuemin={0}
	aria-valuemax={100}
>
	<span style:width="{shown}%"></span>
</div>

<style>
	.track {
		--tone: var(--vk-brand);

		overflow: hidden;
		height: 4px;
		border-radius: var(--radius-round);
		background: var(--vk-neutral-hover);
	}

	span {
		display: block;
		height: 100%;
		border-radius: inherit;
		background: var(--tone);
		transition: width var(--speed-slow) ease;
	}

	.success {
		--tone: var(--vk-success);
	}

	.danger {
		--tone: var(--vk-danger);
	}
</style>
