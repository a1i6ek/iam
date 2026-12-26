<script lang="ts">
	type Props = {
		/** Said to a screen reader; without one the spinner sits beside words
		    that already say what is happening. */
		label?: string;
		size?: 'sm' | 'md' | 'lg';
	};

	let { label, size = 'sm' }: Props = $props();

	const sizes = { sm: 'text-[1em]', md: 'text-[1.5em]', lg: 'text-[2.25em]' };
</script>

<!-- shadcn's spinner, in Remix's loader. -->
<i
	class={[
		'ri-loader-4-line inline-flex shrink-0 animate-spin leading-none motion-reduce:animate-[spin_2.4s_linear_infinite]',
		sizes[size]
	]}
	role={label ? 'status' : undefined}
	aria-label={label}
	aria-hidden={label ? undefined : 'true'}
></i>
