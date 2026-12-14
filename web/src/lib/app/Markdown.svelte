<script lang="ts">
	import { opens, readable, type Piece } from '#lib/model/markdown.ts';

	let { text, links = false }: { text: string; links?: boolean } = $props();

	const pieces = $derived(readable(text));

	function look(p: Piece): string {
		const k = p.kinds;
		return [
			k.includes('heading') && 'font-semibold text-on-surface',
			k.includes('bold') && 'font-semibold text-on-surface',
			k.includes('italic') && 'italic',
			k.includes('strike') && 'line-through',
			(k.includes('code') || k.includes('fence')) && 'rounded-xs bg-surface-container-highest px-1 font-mono text-[0.92em] text-on-surface',
			(k.includes('link') || k.includes('url')) && 'text-primary underline',
			k.includes('quote') && 'text-on-surface-variant italic',
			k.includes('checkbox') && 'text-primary',
			k.includes('rule') && 'text-outline'
		]
			.filter(Boolean)
			.join(' ');
	}
</script>

{#each pieces as p, i (i)}
	{#if links && opens(p.href)}
		<a href={p.href} target="_blank" rel="noopener noreferrer" class={look(p)} onclick={(e) => e.stopPropagation()}>{p.text}</a>
	{:else if p.kinds.includes('bold') || p.kinds.includes('heading')}
		<strong class={look(p)}>{p.text}</strong>
	{:else if p.kinds.includes('code') || p.kinds.includes('fence')}
		<code class={look(p)}>{p.text}</code>
	{:else if p.kinds.includes('italic')}
		<em class={look(p)}>{p.text}</em>
	{:else}
		<span class={look(p)}>{p.text}</span>
	{/if}
{/each}
