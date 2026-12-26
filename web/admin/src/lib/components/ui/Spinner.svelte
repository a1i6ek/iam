<script lang="ts">
	type Props = {
		/** Said to a screen reader; without one the spinner sits beside words
		    that already say what is happening. */
		label?: string;
		size?: 'sm' | 'md' | 'lg';
	};

	let { label, size = 'sm' }: Props = $props();
</script>

<span
	class="spinner"
	data-size={size}
	role={label ? 'status' : undefined}
	aria-label={label}
	aria-hidden={label ? undefined : 'true'}
>
	<svg viewBox="0 0 16 16" focusable="false">
		<circle class="spinner-track" cx="8" cy="8" r="6.5" />
		<circle class="spinner-arc" cx="8" cy="8" r="6.5" />
	</svg>
</span>
