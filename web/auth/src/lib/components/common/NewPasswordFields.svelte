<script lang="ts">
	import { useTranslator } from '#lib/i18n/index.js';
	import { FieldRow } from '#lib/ui/index.js';
	import { PasswordField } from '#lib/ui/index.js';
	import PasswordRules from './PasswordRules.svelte';

	type Props = {
		password: string;
		confirm: string;
		initial?: boolean;
		row?: boolean;
		disabled?: boolean;
		autofocus?: boolean;
	};

	let {
		password = $bindable(''),
		confirm = $bindable(''),
		initial = false,
		row = false,
		disabled = false,
		autofocus = false
	}: Props = $props();

	const t = useTranslator();

	const mismatch = $derived(confirm !== '' && confirm !== password);
	const uid = $props.id();
	const rulesId = `password-rules-${uid}`;
</script>

{#snippet fields()}
	<PasswordField
		label={initial ? t('field.password') : t('field.new_password')}
		bind:value={password}
		autocomplete="new-password"
		{disabled}
		{autofocus}
		describedBy={rulesId}
	/>
	<PasswordField
		label={initial ? t('field.confirm_password') : t('field.confirm_new_password')}
		bind:value={confirm}
		autocomplete="new-password"
		{disabled}
		describedBy={rulesId}
		error={mismatch ? t('field.password_mismatch') : undefined}
	/>
{/snippet}

{#if row}
	<FieldRow>{@render fields()}</FieldRow>
{:else}
	{@render fields()}
{/if}

<PasswordRules id={rulesId} {password} {confirm} />
