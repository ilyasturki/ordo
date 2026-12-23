<script lang="ts">
	import type { Project } from '#lib/core/types.ts';
	import type { Local } from '#lib/local.svelte.ts';
	import { indent, type Line } from '#lib/model/board.ts';
	import { carried, depthAt, dropPlace, entered, holds, isTop, placeOp, slotAllowed, type Moving } from '#lib/model/drag.ts';
	import { active } from '#lib/model/filter.ts';
	import { isLooseId, isSeparator, nextStatus } from '#lib/model/project.ts';
	import { app } from '#lib/paths.ts';
	import CategoryHeader from './CategoryHeader.svelte';
	import SectionLine from './SectionLine.svelte';
	import TaskRow from './TaskRow.svelte';
	import { Reorder } from './reorder.svelte';
	import { hold, openTask, ui } from './ui.svelte';

	let { local, project, lines, top }: { local: Local; project: Project; lines: Line[]; top?: () => number } = $props();

	const pid = $derived(project.id);
	const searching = $derived(ui.query.trim() !== '');

	const drag = new Reorder();
	let list: HTMLElement | undefined = $state();
	let lifted: Line[] = $state.raw([]);
	let last = $state('');
	// A drop's order stays on screen until its edit lands.
	let landing: Line[] | undefined = $state.raw();
	const shown = $derived(drag.key ? lifted : (landing ?? lines));
	const blank = $derived.by(() => {
		if (!drag.key) return entered(shown);
		const at = new Map(lifted.map((l) => [l.key, l]));
		return entered(drag.order().map((k) => at.get(k)!));
	});

	/** A separator between top-level notes, which stands apart from what is above and below it. */
	const apart = (line: Line | undefined) =>
		line !== undefined && isLooseId(line.cat) && (line.kind === 'section' || (line.kind === 'row' && line.row.depth === 0 && isSeparator(line.row.task)));

	/** The list starts with this line, its run's gap aside. */
	const first = (i: number) => i === 1 && shown[0].kind === 'header' && shown[0].category.loose;

	function press(e: PointerEvent, item: Moving) {
		if (searching || !list) return;
		const from = shown;
		const group = carried(from, item.key);
		const others = from.filter((l) => !group.includes(l));
		const level = item.kind === 'row' ? item.row.depth : 0;
		const atTop = isTop(item);
		drag.press(e, {
			key: item.key,
			with: group.length - 1,
			items: [...list.children] as HTMLElement[],
			allowed: (slot) => slotAllowed(others, slot, item),
			sparse: atTop,
			// The space a run of top-level rows opens under a note.
			gap: atTop && !apart(item) ? (slot) => (slot > 0 && !isLooseId(others[slot - 1].cat) ? 16 : 0) : undefined,
			shift: (slot, dx) => (depthAt(others, slot, item, dx, indent) - level) * indent,
			top,
			drop: (order, _, shift) => {
				const by = Math.round(shift / indent);
				const moved = new Map(group.map((l) => [l.key, l.kind === 'row' ? { ...l, row: { ...l.row, depth: l.row.depth + by } } : l]));
				const at = new Map(from.map((l) => [l.key, moved.get(l.key) ?? l]));
				void land(order.map((k) => at.get(k)!), item, from, level + by);
			}
		});
		lifted = from;
		last = group.at(-1)!.key;
	}

	async function land(order: Line[], item: Moving, from: Line[], depth: number) {
		const drop = dropPlace(order, item, from, depth);
		if (!drop) return;
		landing = order;
		ui.cursor = item.key;
		if (active(local.view(pid).filter)) for (const id of holds(from, item)) hold(id);
		const answer = await local.perform(pid, placeOp(drop), { quiet: true });
		if (answer.status === 'applied' && drop.unfold) await local.setFolded(pid, drop.cat, false);
		else if (answer.status === 'refused') local.say(answer.msg ?? '');
		if (landing === order) landing = undefined;
	}

	function cycle(id: string, status: string) {
		ui.cursor = 't:' + id;
		if (active(local.view(pid).filter)) hold(id);
		// The step shows in place; done keeps its Undo, since the row may leave the view.
		void local.perform(pid, { action: 'status.cycle', ids: [id] }, { quiet: nextStatus(status) !== 'completed' });
	}

	function open(e: MouseEvent, id: string) {
		if (e.metaKey || e.ctrlKey || e.shiftKey || e.button !== 0) return;
		e.preventDefault();
		void openTask(pid, id);
	}

	function fold(id: string, folded: boolean) {
		void local.setFolded(pid, id, !folded);
	}
</script>

{#if project.categories.length === 0}
	<div class="flex flex-col items-center gap-4 px-6 py-24 text-center">
		<p class="text-body-large text-on-surface-variant">No top-level notes yet</p>
		<button
			type="button"
			class="text-label-large h-10 cursor-pointer rounded-full bg-secondary-container px-6 text-on-secondary-container hover:shadow-sm"
			onclick={() => (ui.sheet = { kind: 'newCategory', pid })}
		>
			New top-level note
		</button>
		<p class="text-body-medium hidden text-on-surface-variant wide:block"><kbd>A</kbd> adds one, <kbd>?</kbd> shows the keys</p>
	</div>
{:else if searching && lines.length === 0}
	<p class="text-body-large px-6 py-24 text-center text-on-surface-variant">Nothing matches</p>
{:else}
	<div
		bind:this={list}
		{@attach drag.surface}
		role="list"
		aria-label={project.name}
		class={['relative isolate pb-28 select-none [-webkit-touch-callout:none] wide:pb-2', drag.key && 'cursor-grabbing [&_*]:cursor-grabbing']}
	>
		{#if drag.hole}
			<div
				aria-hidden="true"
				data-hole
				class="pointer-events-none absolute inset-x-2 -z-10 rounded-lg bg-primary/8"
				style:top="{drag.hole.top}px"
				style:height="{drag.hole.height}px"
			></div>
		{/if}
		{#each shown as line, i (line.key)}
			<div
				role={line.kind === 'header' && line.category.loose ? 'presentation' : 'listitem'}
				data-line={line.key}
				class={[drag.look(line.key), apart(line) && ['pb-4', first(i) ? 'pt-1' : 'pt-6']]}
				style:transform={drag.transform(line.key)}
				onpointerdown={line.kind === 'row' || line.kind === 'section' ? (e) => press(e, line) : undefined}
			>
				{#if drag.lifts(line.key)}
					<span
						class={[
							'absolute inset-x-2 -z-10 bg-surface-container-high shadow-lg',
							apart(line) ? ['bottom-4', first(i) ? 'top-1' : 'top-6'] : 'inset-y-0',
							drag.key === line.key && 'rounded-t-lg',
							last === line.key && 'rounded-b-lg'
						]}
					></span>
				{/if}
				{#if line.kind === 'header' && line.category.loose}
					<div data-loose-gap class={apart(shown[i + 1]) ? 'h-0' : 'h-4'}></div>
				{:else if line.kind === 'header'}
					<CategoryHeader
						header={line}
						selected={ui.cursor === line.key}
						onclick={() => {
							ui.cursor = line.key;
							ui.sheet = { kind: 'category', pid, cat: line.cat };
						}}
						onFold={searching ? undefined : () => fold(line.cat, line.folded)}
					/>
				{:else if line.kind === 'row'}
					<TaskRow
						row={line.row}
						href={app(`/p/${pid}/t/${line.row.task.id}`)}
						selected={ui.cursor === line.key}
						onCycle={() => cycle(line.row.task.id, line.row.task.status)}
						onOpen={(e) => open(e, line.row.task.id)}
						onFold={searching ? undefined : () => fold(line.row.task.id, line.row.folded)}
					/>
				{:else if line.kind === 'section'}
					<SectionLine section={line} selected={ui.cursor === line.key} onclick={() => (ui.peek = line.revealed ? undefined : line.row.task.id)} />
				{:else if line.kind === 'hidden'}
					<button
						type="button"
						data-key={line.key}
						class={[
							'text-label-large mx-2 block w-[calc(100%-1rem)] cursor-pointer rounded-lg py-3 pr-4 pl-12 text-left text-primary outline-primary hover:bg-primary/8 focus-visible:outline-2',
							ui.cursor === line.key && 'bg-secondary-container'
						]}
						onclick={() => (ui.peek = line.peeking ? undefined : line.cat)}
					>
						{line.peeking ? `Hide the ${line.count} filtered out` : `${line.count} hidden by the filter`}
					</button>
				{:else}
					<p class={['text-body-medium pt-1 pr-4 pb-3 pl-14 text-on-surface-variant', blank.has(line.key) && 'invisible']}>No tasks</p>
				{/if}
			</div>
		{/each}
	</div>
{/if}
