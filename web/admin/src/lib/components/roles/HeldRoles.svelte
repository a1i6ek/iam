<script lang="ts">
	import type { Admin, RoleMapping } from '#lib/api/index.js';
	import { Tooltip } from '#lib/ui/index.js';
	import { explain, type ScopeRow } from './mappings';
	import { canAssign } from './roles';

	type Props = {
		rows: ScopeRow[];
		held: RoleMapping[];
		inherited: number;
		admin: Admin;
		busy: boolean;
		removing: string | null;
		onremove: (role: RoleMapping) => void;
	};

	let { rows, held, inherited, admin, busy, removing, onremove }: Props = $props();
</script>

<div class="panel">
	{#each rows as row (row.key)}
		<div class="row">
			<div class="scope" title={row.clientId}>
				<i
					class={row.key === 'global' ? 'ri-global-line' : 'ri-shield-user-line'}
					style:font-size="15px"
					aria-hidden="true"
				></i>
				<span>{row.name}</span>
			</div>

			<ul class="chips">
				{#each row.roles as role (role.id)}
					{@const removable =
						role.assigned && canAssign(admin, { application_id: role.application?.id ?? null })}
					<li>
						<Tooltip label={explain(role, held)} placement="top">
							<span
								class="chip"
								class:inherited={!role.assigned}
								class:removable
								class:leaving={removing === role.id}
							>
								{#if role.composite}
									<i class="ri-node-tree" style:font-size="13px" aria-hidden="true"></i>
								{/if}
								{role.name}
								{#if removable}
									<button
										type="button"
										class="remove"
										aria-label="Remove {role.name}"
										onclick={() => onremove(role)}
										disabled={busy}
									>
										<i class="ri-close-line" style:font-size="14px" aria-hidden="true"></i>
									</button>
								{/if}
							</span>
						</Tooltip>
					</li>
				{/each}
			</ul>
		</div>
	{:else}
		<p class="none">
			No roles were given directly. Turn on <em>Show inherited</em> to see the
			{inherited} that come with other roles.
		</p>
	{/each}
</div>

<div class="legend">
	<span><span class="swatch"></span>Assigned</span>
	{#if inherited > 0}
		<span><span class="swatch inherited"></span>Inherited — comes with a composite role</span>
	{/if}
	<span
		><i class="ri-node-tree" style:font-size="13px" aria-hidden="true"></i>Composite — includes
		other roles</span
	>
</div>

<style>
	.panel {
		overflow: hidden;
		border: var(--vk-border-width) solid var(--color-border);
		border-radius: var(--radius-box);
	}

	.row {
		display: grid;
		grid-template-columns: 9rem 1fr;
		align-items: start;
		gap: var(--space-3);
		padding: var(--space-2) var(--space-3);
	}

	.row + .row {
		border-top: var(--vk-border-width) solid var(--color-border);
	}

	.scope {
		font: var(--font-heading-sm);
		display: flex;
		align-items: center;
		gap: var(--nudge-6);
		min-width: 0;
		height: 28px;
		color: var(--color-text-hint);
	}

	.scope span {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.chips {
		display: flex;
		flex-wrap: wrap;
		gap: var(--nudge-6);
		margin: 0;
		padding: 0;
		list-style: none;
	}

	.chip {
		font: var(--font-body);
		display: inline-flex;
		align-items: center;
		gap: var(--space-1);
		height: 28px;
		padding: 0 var(--space-2);
		border: var(--vk-border-width) solid var(--color-border);
		border-radius: var(--radius-lg);
		background: var(--color-secondary-alt);
		color: var(--color-text);
		font-family: var(--font-family-mono);
		font-weight: var(--font-weight-regular);
		white-space: nowrap;
		cursor: default;
		transition: opacity var(--speed-fast);
	}

	.chip.removable {
		padding-right: var(--nudge-3);
	}

	.chip.inherited {
		border-style: dashed;
		background: transparent;
		color: var(--color-text-hint);
	}

	.chip.leaving {
		opacity: 0.45;
	}

	.remove {
		display: grid;
		place-items: center;
		width: 22px;
		height: 22px;
		padding: 0;
		border: none;
		border-radius: var(--radius-round);
		background: transparent;
		color: var(--color-text-hint);
		cursor: pointer;
		transition:
			background-color var(--speed-fast),
			color var(--speed-fast);
	}

	.remove:hover:not(:disabled) {
		background: var(--vk-danger-soft);
		color: var(--color-danger);
	}

	.remove:focus-visible {
		outline: 2px solid var(--color-info);
	}

	.none {
		font: var(--font-body-sm);
		margin: 0;
		padding: var(--space-3);
		color: var(--color-text-hint);
	}

	.legend {
		font: var(--font-caption);
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-1) var(--space-4);
		margin-top: var(--space-2);
		color: var(--color-text-hint);
	}

	.legend > span {
		display: inline-flex;
		align-items: center;
		gap: var(--nudge-6);
	}

	.swatch {
		width: 16px;
		height: 10px;
		border: var(--vk-border-width) solid var(--color-border);
		border-radius: var(--radius-lg);
		background: var(--color-secondary-alt);
	}

	.swatch.inherited {
		border-style: dashed;
		background: transparent;
	}

	@media (max-width: 34rem) {
		.row {
			grid-template-columns: 1fr;
			gap: var(--space-2);
		}

		.scope {
			height: auto;
		}
	}
</style>
