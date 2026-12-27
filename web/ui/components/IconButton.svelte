<script lang="ts">
	import type { HTMLButtonAttributes } from 'svelte/elements';
	import type { Side } from '../lib/anchor';
	import type { ControlProps } from '../lib/control';
	import type { IconName } from '../lib/icon';
	import Button from './Button.svelte';
	import Tooltip from './Tooltip.svelte';

	/** Button without the words: the same sizes, looks and states, named by its
	    label, which is its tooltip too. */
	type Props = Omit<HTMLButtonAttributes, 'children' | 'disabled'> &
		ControlProps & {
			icon: IconName;
			label: string;
			placement?: Side;
			expanded?: boolean;
			controls?: string;
		};

	let {
		label,
		placement = 'bottom',
		variant = 'ghost',
		expanded,
		controls,
		...rest
	}: Props = $props();
</script>

<Tooltip {label} {placement}>
	<Button
		{...rest}
		{variant}
		aria-label={label}
		aria-expanded={expanded}
		aria-controls={controls}
	/>
</Tooltip>
