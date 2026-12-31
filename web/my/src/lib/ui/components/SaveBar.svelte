<script lang="ts">
	import Button from './Button.svelte';

	type Props = {
		saving?: boolean;
		ready?: boolean;
		/** What keeps the changes from being saved, said in place of the usual words. */
		problem?: string;
		ondiscard: () => void;
	};

	let { saving = false, ready = true, problem, ondiscard }: Props = $props();
</script>

<div class="save-bar" data-ground="card" role="region" aria-label="Unsaved changes">
	<span class="label"
		><span class="dot" aria-hidden="true"></span>{problem ?? 'Unsaved changes'}</span
	>

	<Button variant="outline" onclick={ondiscard} disabled={saving}>Discard</Button>
	<Button type="submit" loading={saving} disabled={saving || !ready}>Save changes</Button>
</div>

<style>
	.save-bar {
		position: sticky;
		bottom: var(--space-3);
		z-index: 5;
		display: flex;
		align-items: center;
		gap: var(--space-2);
		padding: var(--space-2) var(--space-2) var(--space-2) var(--space-4);
		border-radius: var(--radius-surface);
		background: var(--popover-surface);
		box-shadow: var(--shadow-md);
		animation: save-bar-in var(--speed) ease-out;
	}

	.label {
		display: inline-flex;
		flex: 1;
		align-items: center;
		gap: var(--space-2);
		min-width: 0;
		color: var(--color-text-hint);
		font: var(--font-body);
	}

	.dot {
		flex: none;
		width: 8px;
		height: 8px;
		border-radius: var(--radius-round);
		background: var(--vk-warning);
	}

	@keyframes save-bar-in {
		from {
			opacity: 0;
			transform: translateY(var(--space-2));
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.save-bar {
			animation: none;
		}
	}
</style>
