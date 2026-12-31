<script lang="ts">
	import type { SSODomainProof } from '#lib/api/index.js';
	import { Time } from '#lib/components/common/index.js';
	import { Alert, Badge, Button, IconButton, List, ListItem, TextField } from '#lib/ui/index.js';
	import { domainState } from './state';

	type Props = {
		domains: string[];
		proofs?: SSODomainProof[];
		readOnly?: boolean;
		checking?: string;
		oncheck?: (domain: string) => void;
		onremove: (domain: string) => void;
	};

	let { domains, proofs, readOnly = false, checking, oncheck, onremove }: Props = $props();

	const proofOf = (domain: string) => proofs?.find((proof) => proof.domain === domain);
</script>

<!-- With no proofs, a connection being made: its domains have no records yet. -->
<List look="box" label="Domains">
	{#each domains as domain (domain)}
		{@const proof = proofOf(domain)}
		{@const state = domainState(proof)}
		{@const wanting = proof !== undefined && (!proof.proved || proof.missing_since !== null)}
		<ListItem title={heading} below={wanting ? record : undefined}>
			{#if proof?.checked_at}
				<span class="checked">Last checked <Time value={proof.checked_at} relative /></span>
			{:else if proofs && !proof}
				<span class="checked">Save the changes to get its DNS record</span>
			{/if}
			{#snippet end()}
				{#if !readOnly}
					{#if proof && oncheck}
						<Button
							size="sm"
							variant={wanting ? 'solid' : 'outline'}
							loading={checking === domain}
							disabled={checking !== undefined}
							aria-label="Check {domain}"
							onclick={() => oncheck(domain)}
						>
							Check
						</Button>
					{/if}
					<IconButton
						icon="ri-delete-bin-line"
						label="Remove {domain}"
						onclick={() => onremove(domain)}
					/>
				{/if}
			{/snippet}
		</ListItem>

		{#snippet heading()}
			{domain}
			{#if proofs}<Badge size="sm" tone={state.tone}>{state.label}</Badge>{/if}
		{/snippet}

		{#snippet record()}
			<div class="record">
				{#if proof?.missing_since}
					<Alert tone="warning">
						The record is gone from DNS. Sign-in still works. Put it back, or remove the domain if
						the organisation no longer holds it.
					</Alert>
				{:else}
					<p>
						Ask whoever runs the DNS of {domain} to add this TXT record, then check it. DNS can take a
						few minutes to show it.
					</p>
				{/if}
				<TextField label="Name" value={proof?.record_name ?? ''} readonly copyable />
				<TextField label="Value" value={proof?.record_value ?? ''} readonly copyable />
			</div>
		{/snippet}
	{/each}
</List>

<style>
	.checked,
	p {
		margin: 0;
		color: var(--color-text-hint);
		font: var(--font-body-sm);
	}

	.record {
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
	}
</style>
