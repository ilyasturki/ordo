<script lang="ts">
	import { indent, type Row } from '#lib/model/board.ts';
	import { finished, isNote, isSeparator, priorityLabel, priorityOf, priorityTone, statusLabel } from '#lib/model/project.ts';
	import { progress } from '#lib/model/markdown.ts';
	import Chip from './Chip.svelte';
	import IconButton from './IconButton.svelte';
	import Markdown from './Markdown.svelte';
	import TagDot from './TagDot.svelte';
	import { priorityIcon, statusIcon } from './icons';

	let {
		row,
		href,
		selected = false,
		onCycle,
		onOpen,
		onFold
	}: {
		row: Row;
		href: string;
		selected?: boolean;
		onCycle: () => void;
		onOpen: (e: MouseEvent) => void;
		onFold?: () => void;
	} = $props();

	const t = $derived(row.task);
	const done = $derived(finished(t));
	const priority = $derived(priorityOf(t));
	const tag = $derived(t.tag_color ?? '');
	const checks = $derived(row.preview || t.description ? progress(t.description ?? '') : { done: 0, total: 0 });
	const heading = $derived(isNote(t) && row.under > 0);
	const guide = 'pointer-events-none absolute w-px bg-outline-variant';
</script>

<div
	data-key={'t:' + t.id}
	class={[
		'group relative mx-2 flex min-h-12 items-start rounded-lg',
		selected ? 'bg-secondary-container text-on-secondary-container' : 'hover:bg-on-surface/8',
		row.muted && 'opacity-50'
	]}
	style:padding-left={row.depth ? `${row.depth * indent}px` : undefined}
>
	{#each row.guides as g, k (k)}
		{#if g}<span class={[guide, 'top-0 wide:ml-1', g === 'end' ? 'h-6 wide:h-7' : '-bottom-px']} style:left={`${k * indent + indent - 0.5}px`}></span>{/if}
	{/each}
	{#if row.open}
		<span class={[guide, 'top-[38px] -bottom-px wide:top-[42px] wide:ml-1']} style:left={`${row.depth * indent + indent - 0.5}px`}></span>
	{/if}
	{#if isSeparator(t)}
		<a
			{href}
			onclick={onOpen}
			aria-label={t.title || 'Separator'}
			class="flex h-12 min-w-0 flex-1 items-center gap-2.5 rounded-lg pr-4 pl-3 outline-primary focus-visible:outline-2"
		>
			{#if t.title}
				<span class="h-[3px] w-5 rounded-full bg-on-surface"></span>
				<span class="text-title-small truncate font-bold">{t.title}</span>
			{/if}
			<span class="h-[3px] min-w-5 flex-1 rounded-full bg-on-surface"></span>
			{#if tag}<TagDot color={tag} class="ml-1 size-2.5" />{/if}
		</a>
	{:else if isNote(t)}
		<a {href} onclick={onOpen} class="flex min-h-12 min-w-0 flex-1 items-start rounded-lg pr-3 outline-primary focus-visible:outline-2">
			<span class="grid size-12 shrink-0 place-items-center wide:mx-1" aria-label="Note">
				<span class={['h-0.5 w-2.5 rounded-full', heading ? 'bg-on-surface' : 'bg-on-surface-variant']}></span>
			</span>
			<span class={['min-w-0 flex-1 py-3.5 break-words', heading ? 'text-title-small text-on-surface' : 'text-body-medium text-on-surface-variant']}>
				<span class="block whitespace-pre-line">{t.title}</span>
				{#if row.preview}
					<span class="text-body-small line-clamp-2 whitespace-pre-line"><Markdown text={row.preview} /></span>
				{/if}
				{#if row.images > 0 || checks.total > 0}
					<span class="mt-1.5 flex gap-1.5">
						{#if checks.total > 0}<Chip label={`${checks.done}/${checks.total}`} icon={checks.done === checks.total ? 'check' : 'todo'} />{/if}
						{#if row.images > 0}<Chip label={String(row.images)} icon="image" />{/if}
					</span>
				{/if}
			</span>
			{#if tag}<span class="grid h-12 place-items-center"><TagDot color={tag} /></span>{/if}
		</a>
	{:else}
		<IconButton
			icon={statusIcon(t.status)}
			label={`${statusLabel(t.status)}, change status`}
			tone={t.status === 'in_progress' || t.status === 'completed' ? 'primary' : 'muted'}
			class="wide:m-1"
			onclick={onCycle}
		/>
		<a {href} onclick={onOpen} class="flex min-h-12 min-w-0 flex-1 items-start gap-1 rounded-lg pr-3 outline-primary focus-visible:outline-2">
			<span class="min-w-0 flex-1 py-3 pl-1">
				<span class={['text-body-large line-clamp-2 break-words', done && 'text-on-surface-variant line-through']}>{t.title}</span>
				{#if row.preview}
					<span class="text-body-medium line-clamp-2 whitespace-pre-line text-on-surface-variant"><Markdown text={row.preview} /></span>
				{/if}
				{#if priority || row.images > 0 || checks.total > 0}
					<span class="mt-1.5 flex flex-wrap gap-1.5">
						{#if priority}<Chip label={priorityLabel(priority)} icon={priorityIcon(priority)} tone={done ? '' : priorityTone(priority)} />{/if}
						{#if checks.total > 0}<Chip label={`${checks.done}/${checks.total}`} icon={checks.done === checks.total ? 'check' : 'todo'} />{/if}
						{#if row.images > 0}<Chip label={String(row.images)} icon="image" />{/if}
					</span>
				{/if}
			</span>
			{#if tag}<span class={['grid h-12 place-items-center', done && 'opacity-50']}><TagDot color={tag} /></span>{/if}
		</a>
	{/if}
	{#if row.folded && row.childTotal > 0}
		<span class="grid h-12 place-items-center wide:my-1"><Chip label={`${row.childDone}/${row.childTotal}`} /></span>
	{/if}
	{#if onFold && row.under > 0}
		<IconButton
			icon={row.folded ? 'expandMore' : 'expandLess'}
			label={`${row.folded ? 'Unfold' : 'Fold'} ${isNote(t) ? 'rows under' : 'subtasks of'} ${t.title}`}
			class="wide:m-1"
			onclick={onFold}
		/>
	{/if}
</div>
