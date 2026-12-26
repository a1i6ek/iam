<script module lang="ts">
	/** Up to two letters: a name's first and last word, else an address's first letter. */
	export function initials(name: string | undefined): string {
		const words = (name ?? '')
			.trim()
			.split('@')[0]
			.split(/[\s._-]+/)
			.filter(Boolean);
		if (words.length === 0) return '';
		const letters = words.length === 1 ? [words[0]] : [words[0], words.at(-1) ?? ''];
		return letters
			.map((word) => Array.from(word)[0] ?? '')
			.join('')
			.toLocaleUpperCase();
	}
</script>

<script lang="ts">
	import * as Shadcn from '#lib/components/shadcn/avatar/index.js';

	type Props = {
		src?: string;
		/** Whose picture: its initials stand in until the picture loads, or for none. */
		name?: string;
		size?: 'xs' | 'sm' | 'md' | 'lg';
	};

	let { src, name, size = 'sm' }: Props = $props();

	const sizes = {
		xs: 'size-6 text-[0.625rem]',
		sm: 'size-8 text-xs',
		md: 'size-10 text-sm',
		lg: 'size-16 text-xl'
	};
	const glyphs = { xs: 'text-sm', sm: 'text-base', md: 'text-xl', lg: 'text-3xl' };

	const letters = $derived(initials(name));
</script>

<Shadcn.Root class={['overflow-hidden', sizes[size]]}>
	{#if src}<Shadcn.Image {src} alt="" class="aspect-square size-full object-cover" />{/if}
	<Shadcn.Fallback class="bg-muted text-muted-foreground font-medium select-none">
		{#if letters}
			<span aria-hidden="true">{letters}</span>
		{:else}
			<i class="ri-user-3-fill leading-none {glyphs[size]}" aria-hidden="true"></i>
		{/if}
	</Shadcn.Fallback>
</Shadcn.Root>
