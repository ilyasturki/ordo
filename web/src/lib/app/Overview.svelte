<script lang="ts">
	import { onMount } from 'svelte';
	import type { Local } from '#lib/local.svelte.ts';
	import type { Project } from '#lib/core/types.ts';
	import type { Line } from '#lib/model/board.ts';
	import { cards, cut, moveOp, type Card } from '#lib/model/overview.ts';
	import { finished, isNote } from '#lib/model/project.ts';
	import { app } from '#lib/paths.ts';
	import Icon from './Icon.svelte';
	import { statusIcon } from './icons';
	import { gotoInPlace, openTask, overviewQuery, ui } from './ui.svelte';

	let { local, project, lines }: { local: Local; project: Project; lines: Line[] } = $props();

	const pid = $derived(project.id);
	const all = $derived(cards(lines, project));
	let width = $state(0);
	let root: HTMLElement | undefined = $state();
	// Four columns on a wide screen, three on a tablet, two on a phone; a card goes to the column its place in reading order falls on.
	const count = $derived(width >= 1000 ? 4 : width >= 600 ? 3 : 2);
	const columns = $derived(Array.from({ length: count }, (_, i) => all.filter((_, k) => k % count === i)));

	onMount(() => {
		if (!root) return;
		width = root.clientWidth;
		// Set a frame later: the columns resize what the observer watches, which webkit reports as a loop error.
		const watch = new ResizeObserver(() => requestAnimationFrame(() => (width = root?.clientWidth ?? 0)));
		watch.observe(root);
		return () => watch.disconnect();
	});

	const title = (card: Card) => (card.cat.loose ? 'Top-level tasks' : card.cat.name);

	function back(card: Card) {
		ui.jump = 'c:' + card.cat.id;
		void gotoInPlace(app(`/p/${pid}`));
	}

	type Lift = { id: string; title: string; x: number; y: number; over?: string };
	let lift: Lift | undefined = $state();
	let spent = false;

	function cardAt(x: number, y: number): string | undefined {
		return document.elementFromPoint(x, y)?.closest<HTMLElement>('[data-card]')?.dataset.card;
	}

	function press(e: PointerEvent, id: string, name: string) {
		if (e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey) return;
		const from = { x: e.clientX, y: e.clientY };
		const touch = e.pointerType !== 'mouse';
		let held = !touch;
		let dragging = false;
		const wait = touch ? setTimeout(() => ((held = true), start(from.x, from.y)), 350) : undefined;
		const start = (x: number, y: number) => {
			dragging = true;
			lift = { id, title: name, x, y, over: cardAt(x, y) };
		};
		const block = (ev: TouchEvent) => dragging && ev.cancelable && ev.preventDefault();
		const move = (ev: PointerEvent) => {
			if (!dragging) {
				if (Math.hypot(ev.clientX - from.x, ev.clientY - from.y) < 6) return;
				if (!held) return end(false);
				start(ev.clientX, ev.clientY);
			}
			lift = { id, title: name, x: ev.clientX, y: ev.clientY, over: cardAt(ev.clientX, ev.clientY) };
		};
		const end = (drop: boolean) => {
			clearTimeout(wait);
			removeEventListener('pointermove', move);
			removeEventListener('pointerup', up);
			removeEventListener('pointercancel', cancel);
			removeEventListener('touchmove', block);
			const over = lift?.over;
			if (dragging) {
				spent = true;
				setTimeout(() => (spent = false), 0);
			}
			lift = undefined;
			const to = all.find((c) => c.cat.id === over);
			if (drop && dragging && to && !to.rows.some((r) => r.row.task.id === id)) {
				ui.cursor = 't:' + id;
				void local.perform(pid, moveOp(id, to.cat));
			}
		};
		const up = () => end(true);
		const cancel = () => end(false);
		addEventListener('pointermove', move);
		addEventListener('pointerup', up);
		addEventListener('pointercancel', cancel);
		addEventListener('touchmove', block, { passive: false });
	}

	function open(e: MouseEvent, id: string) {
		if (e.metaKey || e.ctrlKey || e.shiftKey || e.button !== 0) return;
		e.preventDefault();
		if (spent) return;
		void openTask(pid, id);
	}
</script>

<div bind:this={root} role="region" aria-label="Overview" class="px-2 pb-28 select-none wide:pb-2">
	{#if all.length === 0}
		<p class="text-body-large px-6 py-24 text-center text-on-surface-variant">No tasks to show</p>
	{:else}
		<div class="flex items-start gap-2">
			{#each columns as column, i (i)}
				<div class="flex min-w-0 flex-1 flex-col gap-2">
					{#each column as card (card.cat.id)}
						<section
							data-card={card.cat.id}
							aria-label={title(card)}
							class={[
								'rounded-xl border bg-surface-container-low pb-1',
								lift?.over === card.cat.id ? 'border-primary outline-2 outline-primary' : 'border-outline-variant'
							]}
						>
							<button
								type="button"
								data-key={card.key}
								aria-label={`${title(card)}, show in the list`}
								class={[
									'text-title-small block w-full cursor-pointer truncate rounded-t-xl px-3 py-3 text-left text-primary outline-primary hover:bg-on-surface/8 focus-visible:outline-2',
									ui.cursor === card.key && 'bg-secondary-container'
								]}
								onclick={() => back(card)}
							>
								{title(card)}
							</button>
							{#each card.rows.slice(0, cut) as { row, key } (key)}
								{@const t = row.task}
								<a
									data-key={key}
									href={app(`/p/${pid}/t/${t.id}`) + overviewQuery}
									draggable="false"
									style:padding-left={`${0.75 + row.depth * 0.75}rem`}
									class={[
										'text-body-medium mx-1 flex min-h-9 cursor-pointer items-start gap-2 rounded-lg py-1.5 pr-2 outline-primary focus-visible:outline-2',
										ui.cursor === key ? 'bg-secondary-container text-on-secondary-container' : 'hover:bg-on-surface/8',
										lift?.id === t.id && 'opacity-40'
									]}
									onclick={(e) => open(e, t.id)}
									onpointerdown={(e) => press(e, t.id, t.title)}
								>
									<Icon name={isNote(t) ? 'note' : statusIcon(t.status)} class="mt-0.5 size-4 text-on-surface-variant" />
									<span class={['min-w-0 break-words', finished(t) && 'text-on-surface-variant line-through']}>{t.title}</span>
								</a>
							{/each}
							{#if card.rows.length > cut}
								<button
									type="button"
									class="text-label-large mx-1 block w-[calc(100%-0.5rem)] cursor-pointer rounded-lg px-3 py-2 text-left text-primary outline-primary hover:bg-primary/8 focus-visible:outline-2"
									onclick={() => back(card)}
								>
									+{card.rows.length - cut}
								</button>
							{/if}
						</section>
					{/each}
				</div>
			{/each}
		</div>
	{/if}
</div>

{#if lift}
	<div
		class="text-body-medium pointer-events-none fixed z-50 max-w-64 truncate rounded-lg bg-surface-container-highest px-3 py-2 shadow-lg"
		style:left={`${lift.x + 12}px`}
		style:top={`${lift.y + 12}px`}
	>
		{lift.title}
	</div>
{/if}
