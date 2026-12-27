<script lang="ts" generics="Value extends string">
	import type { SelectOption } from '../lib/select';
	import SelectBase, { type SelectProps } from './SelectBase.svelte';

	type Props = Omit<SelectProps, 'options'> & {
		options: readonly (Value | SelectOption<Value>)[];
		value: Value[];
		onchange?: (value: Value[]) => void;
	};

	let { value = $bindable(), onchange, ...rest }: Props = $props();

	function pick(next: string[]) {
		value = next as Value[];
		onchange?.(value);
	}
</script>

<SelectBase {...rest} multiple values={value} onpick={pick} />
