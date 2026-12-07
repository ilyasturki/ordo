<script lang="ts">
	import type { Section } from '#lib/model/board.ts';
	import TagDot from './TagDot.svelte';

	let { section, selected = false, onclick }: { section: Section; selected?: boolean; onclick: () => void } = $props();

	const label = $derived(section.row.task.title);
	const count = $derived(section.revealed ? `hide ${section.count}` : `${section.count} hidden`);
	const tag = $derived(section.row.task.tag_color ?? '');
</script>

<div
	data-key={section.key}
	class={['mx-2 flex rounded-lg', selected ? 'bg-secondary-container text-on-secondary-container' : 'hover:bg-on-surface/8']}
>
	<button
		type="button"
		{onclick}
		aria-expanded={section.revealed}
		class="flex h-12 min-w-0 flex-1 cursor-pointer items-center gap-2.5 rounded-lg pr-4 pl-3 outline-primary focus-visible:outline-2"
	>
		<span class="h-[3px] w-5 shrink-0 rounded-full bg-on-surface"></span>
		<span class="text-title-small truncate"
			><span class="font-bold">{label}</span><span class="text-on-surface-variant">{label ? ' · ' : ''}{count}</span></span
		>
		<span class="h-[3px] min-w-5 flex-1 rounded-full bg-on-surface"></span>
		{#if tag}<TagDot color={tag} class="ml-1 size-2.5" />{/if}
	</button>
</div>
