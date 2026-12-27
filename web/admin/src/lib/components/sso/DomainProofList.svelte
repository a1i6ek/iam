<script lang="ts">
	import type { SSODomainProof } from '#lib/api/index.js';
	import { Badge, Button, List, ListItem, TextField } from '#lib/ui/index.js';

	type Props = {
		proofs: SSODomainProof[];
		canWrite: boolean;
		checking?: string;
		oncheck: (domain: string) => void;
	};

	let { proofs, canWrite, checking, oncheck }: Props = $props();

	const status = (proof: SSODomainProof) => (proof.proved ? 'Proved' : 'Not proved');
</script>

<List look="box" label="Domain proofs">
	{#each proofs as proof (proof.domain)}
		<ListItem title={proof.domain}>
			{#if !proof.proved}
				<TextField label="TXT record name" value={proof.record_name} readonly copyable />
				<TextField label="TXT record value" value={proof.record_value} readonly copyable />
			{/if}
			{#snippet end()}
				<Badge tone={proof.proved ? 'success' : 'neutral'}>{status(proof)}</Badge>
				{#if canWrite && !proof.proved}
					<Button
						variant="outline"
						loading={checking === proof.domain}
						onclick={() => oncheck(proof.domain)}
					>
						Check
					</Button>
				{/if}
			{/snippet}
		</ListItem>
	{/each}
</List>
