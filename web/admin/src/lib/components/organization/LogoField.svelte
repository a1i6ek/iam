<script lang="ts">
	import { organizationApi, type Organization } from '#lib/api/index.js';
	import { notify } from '#lib/components/common/index.js';
	import { Button } from '#lib/ui/index.js';
	import { ORGANIZATION_LOGO } from '#lib/constants.js';
	import { logoProblem } from './settings';

	type Props = {
		version: string;
		name: string;
		editable: boolean;
		onsaved: (organization: Organization) => void;
	};

	let { version, name, editable, onsaved }: Props = $props();

	const initial = $derived(Array.from(name.trim())[0]?.toLocaleUpperCase() ?? '');

	const id = $props.id();

	let file: HTMLInputElement | undefined = $state();
	let busy = $state<'upload' | 'remove' | null>(null);

	const src = $derived(organizationApi.logoUrl(version));

	async function upload(event: Event & { currentTarget: HTMLInputElement }) {
		const chosen = event.currentTarget.files?.[0];
		event.currentTarget.value = '';
		if (!chosen) return;

		const problem = logoProblem(chosen);
		if (problem) {
			notify.problem(problem);
			return;
		}

		busy = 'upload';
		try {
			const result = await organizationApi.uploadLogo(chosen);
			onsaved(result.organization);
			notify.success('Logo saved', 'Emails sent from now on show it.');
		} catch (err) {
			notify.error(err, 'Could not save the logo');
		} finally {
			busy = null;
		}
	}

	async function remove() {
		busy = 'remove';
		try {
			const result = await organizationApi.removeLogo();
			onsaved(result.organization);
			notify.success('Logo removed', 'Emails show the name alone.');
		} catch (err) {
			notify.error(err, 'Could not remove the logo');
		} finally {
			busy = null;
		}
	}
</script>

<div class="logo-field" role="group" aria-labelledby="{id}-label">
	<div class="preview">
		{#if src}
			<img {src} alt="App logo" />
		{:else}
			<span
				class="fallback"
				title="The name's first letter, until a logo is uploaded"
				aria-hidden="true"
			>
				{initial}
			</span>
		{/if}
	</div>

	<div class="text">
		<span class="label" id="{id}-label">
			Email logo
			{#if !version}<span class="default">None</span>{/if}
		</span>
		<span class="hint">
			A square logo, beside the name at the top of every email. PNG or JPEG, up to 512 KB; emails
			show it at 40 pixels, so a small file is best.
		</span>

		{#if editable}
			<div class="actions">
				<input
					id="{id}-file"
					bind:this={file}
					type="file"
					accept={ORGANIZATION_LOGO.accept}
					aria-label="Choose an email logo"
					hidden
					onchange={upload}
				/>
				<Button
					icon="ri-upload-2-line"
					variant="outline"
					loading={busy === 'upload'}
					disabled={busy !== null}
					onclick={() => file?.click()}
				>
					{version ? 'Replace' : 'Upload'}
				</Button>
				{#if version}
					<Button
						variant="ghost"
						colorPalette="danger"
						loading={busy === 'remove'}
						disabled={busy !== null}
						onclick={remove}
					>
						Remove
					</Button>
				{/if}
			</div>
		{/if}
	</div>
</div>

<style>
	.logo-field {
		display: flex;
		align-items: center;
		gap: var(--space-3);
		min-width: 0;
	}

	.preview {
		display: grid;
		flex-shrink: 0;
		place-items: center;
		width: 72px;
		height: 72px;
		overflow: hidden;
		border-radius: var(--radius-lg);
		background: var(--color-well);
	}

	.preview img {
		width: 100%;
		height: 100%;
		object-fit: contain;
	}

	.fallback {
		font: var(--font-heading-xl);
		display: grid;
		place-items: center;
		width: 100%;
		height: 100%;
		border-radius: var(--radius-lg);
		background: var(--color-accent);
		color: var(--color-accent-text);
		font-family: var(--font-family-sans);
		line-height: 1;
		letter-spacing: -0.02em;
		user-select: none;
		-webkit-font-smoothing: antialiased;
	}

	.text {
		display: flex;
		flex-direction: column;
		gap: var(--nudge-2);
		min-width: 0;
	}

	.label {
		font: var(--font-heading-sm);
		display: flex;
		align-items: center;
		gap: var(--space-1);
		color: var(--color-text);
	}

	.default {
		font: var(--font-caption);
		color: var(--color-text-hint);
	}

	.hint {
		font: var(--font-caption);
		color: var(--color-text-hint);
	}

	.actions {
		display: flex;
		gap: var(--space-1);
		margin-top: var(--space-1);
	}
</style>
