<script lang="ts">
	import type { ApplicationProfile } from '#lib/api/index.js';
	import { profiles } from './applications';

	type Props = {
		value: ApplicationProfile;
		onchange: (profile: ApplicationProfile) => void;
	};

	let { value, onchange }: Props = $props();

	const order = Object.keys(profiles) as ApplicationProfile[];
</script>

<fieldset class="picker">
	<legend>What kind of application is it?</legend>
	<p class="lead">
		The kind decides everything else: how it proves who it is, where people may be sent back to, and
		what it may ask for. It cannot be changed later.
	</p>

	<div class="options">
		{#each order as profile (profile)}
			{@const kind = profiles[profile]}
			<label class="option" data-ground="card" class:chosen={value === profile}>
				<input
					type="radio"
					name="profile"
					value={profile}
					checked={value === profile}
					onchange={() => onchange(profile)}
				/>
				<span class="mark" aria-hidden="true"><i class={kind.icon}></i></span>
				<span class="text">
					<strong>{kind.label}</strong>
					<span>{kind.description}</span>
					<span class="facts">
						<span><i class="ri-key-2-line" aria-hidden="true"></i>{kind.credential}</span>
						<span><i class="ri-user-line" aria-hidden="true"></i>{kind.signIn}</span>
					</span>
				</span>
			</label>
		{/each}
	</div>
</fieldset>

<style>
	.picker {
		display: grid;
		gap: var(--space-3);
		min-width: 0;
		margin: 0;
		padding: 0;
		border: 0;
	}

	legend {
		font: var(--font-heading-md);
		padding: 0;
	}

	.lead {
		font: var(--font-body-sm);
		margin: 0;
		color: var(--color-text-hint);
	}

	.options {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(16rem, 1fr));
		gap: var(--space-3);
	}

	.option {
		position: relative;
		display: flex;
		align-items: flex-start;
		gap: var(--space-3);
		padding: var(--space-3) var(--space-4);
		border: var(--vk-border-width) solid var(--color-border);
		border-radius: var(--radius-box);
		cursor: pointer;
		transition:
			border-color var(--speed),
			background var(--speed);
		background: var(--color-surface);
	}

	.option:hover {
		border-color: var(--color-border-strong);
	}

	.option.chosen {
		border-color: var(--color-primary);
		background: var(--vk-info-soft);
	}

	.option:has(input:focus-visible) {
		outline: 2px solid var(--color-focus);
		outline-offset: 2px;
	}

	input {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip-path: inset(50%);
		white-space: nowrap;
	}

	.mark {
		font: var(--font-body);
		display: grid;
		flex: none;
		place-items: center;
		width: 36px;
		height: 36px;
		border-radius: var(--radius-lg);
		background: var(--color-secondary);
	}

	.chosen .mark {
		background: var(--color-primary);
		color: var(--color-primary-text);
	}

	.text {
		font: var(--font-body);
		display: grid;
		gap: var(--nudge-2);
		min-width: 0;
	}

	.text strong {
		font: var(--font-body);
	}

	@media (prefers-reduced-motion: reduce) {
		.option {
			transition: none;
		}
	}

	.facts {
		font: var(--font-body-sm);
		display: flex;
		flex-direction: column;
		gap: var(--nudge-2);
		margin-top: var(--space-1);
		color: var(--color-text-hint);
	}

	.facts i {
		margin-right: var(--space-1);
	}
</style>
