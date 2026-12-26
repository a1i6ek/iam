<script lang="ts">
	import { LIMITS } from '#lib/constants.js';
	import { useTranslator } from '#lib/i18n/index.js';
	import { longEnough } from '#lib/utils/password.js';

	type Props = {
		id: string;
		password: string;
		confirm: string;
	};

	let { id, password, confirm }: Props = $props();

	const t = useTranslator();

	const rules = $derived([
		{
			key: 'length',
			met: longEnough(password),
			text: t('field.rule_length', { count: LIMITS.passwordMin })
		},
		...[
			{
				key: 'max',
				met: [...password].length <= LIMITS.passwordMax,
				text: t('field.rule_max', { count: LIMITS.passwordMax })
			}
		].filter((rule) => !rule.met),
		{ key: 'match', met: password !== '' && confirm === password, text: t('field.rule_match') }
	]);
</script>

<ul {id} class="rules">
	{#each rules as rule (rule.key)}
		<li class:met={rule.met}>
			<i class={rule.met ? 'ri-checkbox-circle-fill' : 'ri-circle-line'} aria-hidden="true"></i>
			<span>{rule.text}</span>
			<span class="visually-hidden">{rule.met ? t('field.rule_met') : t('field.rule_not_met')}</span
			>
		</li>
	{/each}
</ul>

<style>
	.rules {
		display: grid;
		gap: var(--nudge-4);
		margin: 0;
		padding: 0;
		color: var(--color-text-hint);
		font: var(--font-body-sm);
		list-style: none;
	}

	li {
		display: flex;
		align-items: center;
		gap: var(--space-2);
	}

	li i {
		font-size: var(--icon-md);
	}

	.met {
		color: var(--color-text);
	}

	.met i {
		color: var(--color-success);
	}

	.visually-hidden {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip-path: inset(50%);
		white-space: nowrap;
	}
</style>
