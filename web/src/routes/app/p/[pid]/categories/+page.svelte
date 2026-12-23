<script lang="ts">
	import { tick } from 'svelte';
	import { page } from '$app/state';
	import Icon from '#lib/app/Icon.svelte';
	import IconButton from '#lib/app/IconButton.svelte';
	import { Reorder } from '#lib/app/reorder.svelte.ts';
	import { gotoInPlace, ui, wide } from '#lib/app/ui.svelte.ts';
	import type { Task } from '#lib/core/types.ts';
	import { lines } from '#lib/model/board.ts';
	import { finished, isNote, isSeparator, topRows } from '#lib/model/project.ts';
	import { app } from '#lib/paths.ts';
	import { session } from '#lib/session.svelte.ts';

	// The phone's top-level rows page: each row with its menu, and moves where the phone drags.
	const local = session.local!;
	const pid = $derived(page.params.pid ?? '');
	const project = $derived(local.project(pid));
	const drag = new Reorder();
	let bar: HTMLElement | undefined = $state();
	let list: HTMLElement | undefined = $state();
	// A drop's order stays on screen until its edit lands.
	let landing: string[] | undefined = $state.raw();

	const rows = $derived.by(() => {
		const all = project ? topRows(project) : [];
		if (!landing) return all;
		const at = new Map(landing.map((id, i) => [id, i]));
		return [...all].sort((a, b) => (at.get(a.id) ?? Infinity) - (at.get(b.id) ?? Infinity));
	});

	let known: Set<string> | undefined;
	$effect(() => {
		const added = rows.find((t) => known && !known.has(t.id))?.id;
		known = new Set(rows.map((t) => t.id));
		if (added) void tick().then(() => list?.querySelector(`[data-line="${added}"]`)?.scrollIntoView({ block: 'nearest' }));
	});

	const nameOf = (row: Task) => row.title || 'Separator';

	function press(e: PointerEvent, row: Task) {
		const items = (e.currentTarget as HTMLElement).parentElement?.children;
		if (!items) return;
		drag.press(e, {
			key: row.id,
			items: [...items] as HTMLElement[],
			top: () => bar?.getBoundingClientRect().bottom ?? 0,
			drop: (order) => void land(row, order)
		});
	}

	async function land(row: Task, ids: string[]) {
		landing = ids;
		const before = ids[ids.indexOf(row.id) + 1] ?? '';
		await local.perform(pid, { action: 'category.place', cat: row.id, before }, { quiet: true });
		if (landing === ids) landing = undefined;
	}

	/** Moves a row one place, by naming the one it lands above. */
	function shift(row: Task, up: boolean) {
		const at = rows.findIndex((t) => t.id === row.id);
		const to = at + (up ? -1 : 1);
		if (to < 0 || to >= rows.length) return;
		const before = up ? rows[to].id : (rows[to + 1]?.id ?? '');
		void local.perform(pid, { action: 'category.place', cat: row.id, before }, { quiet: true });
	}

	function go(row: Task) {
		const key = (isNote(row) ? 'c:' : 't:') + row.id;
		if (!lines(project!, local.view(pid).filter).some((l) => l.key === key)) {
			local.say(`“${nameOf(row)}” is hidden by the filter`);
			return;
		}
		ui.jump = key;
		if (!wide()) void gotoInPlace(app(`/p/${pid}`));
	}

	function firstOnScreen(): string {
		const from = bar!.getBoundingClientRect().bottom;
		// A row counts while its middle shows.
		const seen = [...list!.querySelectorAll<HTMLElement>('[data-line]')].find((el) => el.getBoundingClientRect().bottom - el.offsetHeight / 2 > from);
		return seen?.dataset.line ?? '';
	}

	function back() {
		void gotoInPlace(app(`/p/${pid}`));
	}
</script>

{#if project}
	<article aria-label="Top-level rows" class="flex min-h-dvh flex-col bg-surface wide:h-full wide:min-h-0 wide:overflow-y-auto wide:rounded-xl wide:bg-surface-container-low">
		<header bind:this={bar} class="sticky top-0 z-20 flex h-16 shrink-0 items-center gap-1 bg-inherit px-1 wide:h-14 wide:px-2">
			<IconButton icon="back" label="Back" tone="plain" class="wide:hidden" onclick={back} />
			<h1 class="text-title-large min-w-0 flex-1 truncate px-3">{project.name} top-level rows</h1>
			<IconButton icon="add" label="New top-level note" onclick={() => (ui.sheet = { kind: 'newCategory', pid, above: firstOnScreen() })} />
			<IconButton icon="close" label="Close" class="max-wide:hidden" onclick={back} />
		</header>
		<div
			bind:this={list}
			{@attach drag.surface}
			role="list"
			aria-label="Top-level rows"
			class={['px-2 pb-24 select-none [-webkit-touch-callout:none]', drag.key && 'cursor-grabbing [&_*]:cursor-grabbing']}
		>
			{#each rows as row, at (row.id)}
				<div role="listitem" data-line={row.id} class={drag.look(row.id)} style:transform={drag.transform(row.id)} onpointerdown={(e) => press(e, row)}>
					{#if drag.key === row.id}<span class="absolute inset-0 -z-10 rounded-lg bg-surface-container-high shadow-lg"></span>{/if}
					<div class="flex min-h-14 items-center rounded-lg pr-1 pl-2 hover:bg-on-surface/8">
						<button
							type="button"
							aria-label={isSeparator(row) ? nameOf(row) : undefined}
							class="flex min-h-12 min-w-0 flex-1 cursor-pointer items-center gap-2.5 rounded-lg px-3 py-3 text-left outline-primary focus-visible:outline-2"
							onclick={() => go(row)}
						>
							{#if isSeparator(row)}
								{#if row.title}
									<span class="h-[3px] w-5 shrink-0 rounded-full bg-on-surface"></span>
									<span class="text-title-small truncate font-bold">{row.title}</span>
								{/if}
								<span class="h-[3px] min-w-5 flex-1 rounded-full bg-on-surface"></span>
								{#if row.pinned}<Icon name="pin" class="size-4 shrink-0 text-on-surface-variant" />{/if}
							{:else}
								<span
									class={[
										'min-w-0 truncate',
										isNote(row) ? 'text-title-medium' : 'text-body-large',
										finished(row) && !isNote(row) && 'text-on-surface-variant line-through'
									]}
								>
									{row.title}
								</span>
								{#if row.pinned}<Icon name="pin" class="size-4 shrink-0 text-on-surface-variant" />{/if}
							{/if}
						</button>
						<IconButton icon="arrowUp" label={`Move ${nameOf(row)} up`} disabled={at === 0} onclick={() => shift(row, true)} />
						<IconButton icon="arrowDown" label={`Move ${nameOf(row)} down`} disabled={at === rows.length - 1} onclick={() => shift(row, false)} />
						<IconButton
							icon="more"
							label={`Edit ${nameOf(row)}`}
							onclick={() => (ui.sheet = isNote(row) ? { kind: 'category', pid, cat: row.id } : { kind: 'row', pid, id: row.id })}
						/>
					</div>
				</div>
			{:else}
				<p class="text-body-large px-4 py-16 text-center text-on-surface-variant">Nothing at the top level yet</p>
			{/each}
		</div>
	</article>
{/if}
