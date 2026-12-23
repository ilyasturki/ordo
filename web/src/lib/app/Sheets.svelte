<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { untrack } from 'svelte';
	import type { Answer, Op } from '#lib/core/types.ts';
	import type { Local } from '#lib/local.svelte.ts';
	import { addedLineShows, lineAfter, noteBelow } from '#lib/model/board.ts';
	import { category as findCategory, clashOptions, deletedWith, find, groupKey, hasVersion, isSeparator, moveTargets, noteGroups, projectDeletedWith, projectGroups, separatorAbove, topRows, under, type ClashOption } from '#lib/model/project.ts';
	import { app } from '#lib/paths.ts';
	import { session } from '#lib/session.svelte.ts';
	import { addAbove } from './actions';
	import AddSheet from './AddSheet.svelte';
	import Dialog from './Dialog.svelte';
	import FilterSheet from './FilterSheet.svelte';
	import HelpSheet from './HelpSheet.svelte';
	import NameSheet from './NameSheet.svelte';
	import Sheet from './Sheet.svelte';
	import SheetAction from './SheetAction.svelte';
	import SyncSheet from './SyncSheet.svelte';
	import TextButton from './TextButton.svelte';
	import { gotoInPlace, ui, wide } from './ui.svelte';

	let { local }: { local: Local } = $props();

	const sheet = $derived(ui.sheet);
	// A handler reads its sheet's values before this: they are gone after it.
	const close = () => (ui.sheet = undefined);

	let clash: { taken: string; options: ClashOption[]; pick: (o: ClashOption | undefined) => void } | undefined = $state();

	/** A taken category name asks what frees it; the sheet stays open until a pick lands or is cancelled. */
	async function named(pid: string, name: string, edit: (name: string) => Op): Promise<boolean> {
		const a = await local.perform(pid, edit(name), { quiet: true });
		if (!a.clash) {
			if (a.status !== 'applied' && a.status !== 'unchanged') local.say(a.msg ?? '');
			return a.status === 'applied';
		}
		const found = a.clash;
		const mine = edit(name);
		const options = clashOptions(found, name);
		const pick = await new Promise<ClashOption | undefined>((resolve) => {
			clash = { taken: findCategory(local.project(pid)!, found.taken)?.name ?? '', options, pick: resolve };
		});
		clash = undefined;
		if (!pick) return false;
		if (mine.action === 'category.rename' && pick.renames.length > 1) {
			const all = pick.renames.map((r) => ({ id: r.cat ?? mine.cat!, to: r.to }));
			const op: Op = { action: 'category.renames', ids: all.map((r) => r.id), lines: all.map((r) => r.to) };
			return local.performAll(pid, [op], `Renamed ${all.length} top-level notes`);
		}
		const ops = pick.renames.map((r): Op => (r.cat && r.cat !== mine.cat ? { action: 'category.rename', cat: r.cat, title: r.to } : edit(r.to)));
		return local.performAll(pid, ops, ops.length > 1 ? `Renamed ${ops.length} top-level notes` : '');
	}

	// The note a new one lands above, as the list stood when its sheet opened.
	let below = '';
	$effect.pre(() => {
		const s = sheet;
		if (s?.kind !== 'newCategory') return;
		below = untrack(() => {
			if (s.above !== undefined) return s.above;
			const card = page.url.searchParams.get('vue') === 'grille' && cardOnScreen(s.pid);
			if (card) return card;
			return noteBelow(local.project(s.pid)!, wide() && showing(ui.cursor) ? ui.cursor : '', ui.focus);
		});
	});

	/** Whether that row of the list shows under the bar, by its middle. */
	function showing(key: string): boolean {
		const box = document.querySelector(`[aria-label="Tasks"] [data-key="${key}"]`)?.getBoundingClientRect();
		if (!box) return false;
		const from = document.querySelector('[aria-label="Tasks"] > header')?.getBoundingClientRect().bottom ?? 0;
		const middle = box.top + box.height / 2;
		return middle > from && middle < innerHeight;
	}

	/** The first note, in the project's order, whose overview card is on screen. */
	function cardOnScreen(pid: string): string | undefined {
		const from = document.querySelector('[aria-label="Tasks"] > header')?.getBoundingClientRect().bottom ?? 0;
		return noteGroups(local.project(pid)!).find((c) => {
			const box = document.querySelector(`[data-card="${c.id}"]`)?.getBoundingClientRect();
			return box && box.bottom > from && box.top < innerHeight;
		})?.id;
	}

	async function addNote(pid: string, name: string): Promise<boolean> {
		const had = new Set(topRows(local.held(pid)!).map((t) => t.id));
		const before = below;
		if (!(await named(pid, name, (title) => ({ action: 'category.add', title, before })))) return false;
		const added = topRows(local.held(pid)!).find((t) => !had.has(t.id));
		if (!added) return true;
		ui.searching = false;
		ui.query = '';
		ui.jump = 'c:' + added.id;
		if (page.url.searchParams.get('vue') === 'grille') void gotoInPlace(app(`/p/${pid}`));
		return true;
	}

	async function addSeparatorAbove(pid: string, note: string, title: string): Promise<boolean> {
		const id = crypto.randomUUID();
		const ops = separatorAbove(local.held(pid)!, note, title, id);
		if (ops.length === 0) return true;
		if (ops.length === 1) {
			if (!applied(await local.perform(pid, ops[0], { quiet: true }))) return false;
		} else if (!(await local.performAll(pid, ops, 'Added a separator'))) return false;
		ui.cursor = 't:' + id;
		return true;
	}

	function applied(a: Answer): boolean {
		if (a.status !== 'applied') local.say(a.msg ?? '');
		return a.status === 'applied';
	}

	async function unfold(pid: string, cat: string) {
		await local.setFolded(pid, cat, false);
	}

	function lineSheet(pid: string, cat: string, type: 'note' | 'separator') {
		const c = findCategory(local.project(pid)!, cat);
		const after = c ? lineAfter(c, ui.lastLine) : '';
		if (c && !addedLineShows(c, local.view(pid).filter, type, after)) {
			close();
			local.say(`Clear the filter to add a ${type} here`);
		} else ui.sheet = { kind: 'line', pid, cat, after: after || undefined, type };
	}
</script>

{#if sheet?.kind === 'add' && local.project(sheet.pid)}
	<AddSheet {local} pid={sheet.pid} cat={sheet.cat} after={sheet.after} onclose={close} />
{:else if sheet?.kind === 'filter' && local.project(sheet.pid)}
	<FilterSheet {local} pid={sheet.pid} onclose={close} />
{:else if sheet?.kind === 'sync' && session.sync}
	<SyncSheet sync={session.sync} {local} onclose={close} />
{:else if sheet?.kind === 'help'}
	<HelpSheet onclose={close} />
{:else if sheet?.kind === 'newProject'}
	<NameSheet
		open
		label="New project"
		placeholder="New project"
		action="Add"
		onclose={close}
		onDone={async (name) => {
			const a = await local.perform('', { action: 'project.create', title: name }, { quiet: true });
			if (!applied(a)) return false;
			const space = local.workspaces.find((w) => w.key === local.workspace && w.key !== '');
			if (space) await local.perform(a.row!, { action: 'project.group', value: space.name }, { quiet: true });
			await goto(app(`/p/${a.row}`));
			return true;
		}}
	/>
{:else if sheet?.kind === 'project' && local.project(sheet.pid)}
	{@const p = local.project(sheet.pid)!}
	{@const pid = sheet.pid}
	<NameSheet
		open
		label="Project"
		initial={p.name}
		placeholder="Project name"
		action="Rename"
		plain
		onclose={close}
		onDone={async (name) => applied(await local.perform(pid, { action: 'project.rename', title: name }, { quiet: true }))}
	>
		{#snippet extra()}
			<SheetAction
				icon="pin"
				label={p.pinned ? 'Unpin' : 'Pin'}
				onclick={() => {
					void local.perform(pid, { action: 'project.pin', value: String(!p.pinned) }, { quiet: true });
					close();
				}}
			/>
			<SheetAction icon="group" label="Group" onclick={() => (ui.sheet = { kind: 'group', pid })} />
			<SheetAction icon="newFolder" label="New top-level note" onclick={() => (ui.sheet = { kind: 'newCategory', pid })} />
			<SheetAction icon="delete" label="Delete project" danger onclick={() => (ui.sheet = { kind: 'deleteProject', pid })} />
		{/snippet}
	</NameSheet>
{:else if sheet?.kind === 'group' && local.project(sheet.pid)}
	{@const p = local.project(sheet.pid)!}
	{@const pid = sheet.pid}
	{@const group = p.group ?? ''}
	<NameSheet
		open
		label="Group"
		initial={group}
		placeholder="Group"
		action="Set"
		blankAllowed
		onclose={close}
		onDone={async (name) => name === group || applied(await local.perform(pid, { action: 'project.group', value: name }, { quiet: true }))}
	>
		{#snippet extra()}
			{@const groups = projectGroups(local.projects)}
			{#if groups.length}
				<div class="flex flex-wrap gap-2 px-4 pb-4">
					{#each groups as g (g)}
						{@const on = g.toLowerCase() === groupKey(p)}
						<button
							type="button"
							aria-pressed={on}
							class={[
								'text-label-large flex h-8 cursor-pointer items-center rounded-sm border px-3',
								on ? 'border-transparent bg-secondary-container text-on-secondary-container' : 'border-outline-variant text-on-surface-variant hover:bg-on-surface/8'
							]}
							onclick={() => {
								const pick = on ? '' : g;
								if (pick !== group) void local.perform(pid, { action: 'project.group', value: pick }, { quiet: true });
								close();
							}}
						>
							{g}
						</button>
					{/each}
				</div>
			{/if}
		{/snippet}
	</NameSheet>
{:else if sheet?.kind === 'category' && local.project(sheet.pid) && findCategory(local.project(sheet.pid)!, sheet.cat)}
	{@const p = local.project(sheet.pid)!}
	{@const pid = sheet.pid}
	{@const cat = findCategory(p, sheet.cat)!}
	<NameSheet
		open
		label="Top-level note"
		initial={cat.name}
		placeholder="Top-level note name"
		action="Rename"
		plain
		paused={!!clash}
		onclose={close}
		onDone={(name) => named(pid, name, (title) => ({ action: 'category.rename', cat: cat.id, title }))}
	>
		{#snippet extra()}
			{#if hasVersion(cat.name)}
				<SheetAction
					icon="add"
					label="Add next version"
					onclick={() => {
						void local.perform(pid, { action: 'version.next', cat: cat.id });
						close();
					}}
				/>
			{/if}
			{#if !cat.pinned}
				<SheetAction icon="newFolder" label="New top-level note above" onclick={() => (ui.sheet = { kind: 'newCategory', pid, above: cat.id })} />
			{/if}
			<SheetAction icon="separator" label="Add separator above" onclick={() => addAbove(local, pid, cat.id)} />
			<SheetAction icon="separator" label="Add separator inside" onclick={() => lineSheet(pid, cat.id, 'separator')} />
			<SheetAction icon="note" label="Add a note" onclick={() => lineSheet(pid, cat.id, 'note')} />
			<SheetAction
				icon="pin"
				label={cat.pinned ? 'Unpin' : 'Pin'}
				onclick={() => {
					void local.perform(pid, { action: 'row.pin', ids: [cat.id], value: String(!cat.pinned) });
					close();
				}}
			/>
			<SheetAction icon="delete" label="Delete top-level note" danger onclick={() => (ui.sheet = { kind: 'deleteCategory', pid, cat: cat.id })} />
		{/snippet}
	</NameSheet>
{:else if sheet?.kind === 'newCategory' && local.project(sheet.pid)}
	{@const pid = sheet.pid}
	<NameSheet
		open
		label="New top-level note"
		placeholder="New top-level note"
		action="Add"
		paused={!!clash}
		onclose={close}
		onDone={(name) => addNote(pid, name)}
	/>
{:else if sheet?.kind === 'line' && local.project(sheet.pid)}
	{@const { pid, cat, after, above, type } = sheet}
	<NameSheet
		open
		label={type === 'note' ? 'New note' : 'New separator'}
		placeholder={type === 'note' ? 'Note' : 'Separator label'}
		action="Add"
		blankAllowed={type === 'separator'}
		onclose={close}
		onDone={async (text) => {
			if (above) return addSeparatorAbove(pid, above, text);
			const a = await local.perform(pid, { action: type === 'note' ? 'note.add' : 'separator.add', cat: under(cat), ids: after ? [after] : [], title: text }, { quiet: true });
			if (!applied(a)) return false;
			await unfold(pid, cat);
			if (a.row) {
				ui.cursor = 't:' + a.row;
				ui.lastLine = a.row;
			}
			return true;
		}}
	/>
{:else if sheet?.kind === 'row' && local.project(sheet.pid) && find(local.project(sheet.pid)!, sheet.id)}
	{@const { pid, id } = sheet}
	{@const task = find(local.project(pid)!, id)!.task}
	{@const line = isSeparator(task)}
	<NameSheet
		open
		label={line ? 'Separator label' : 'Task title'}
		heading={line ? 'Separator' : undefined}
		initial={task.title}
		placeholder={line ? 'Separator label' : 'Task title'}
		action="Rename"
		plain
		blankAllowed={line}
		onclose={close}
		onDone={async (title) => title === task.title || applied(await local.perform(pid, { action: 'task.title', ids: [id], title, base: task.title }, { quiet: true }))}
	>
		{#snippet extra()}
			<SheetAction
				icon="pin"
				label={task.pinned ? 'Unpin' : 'Pin'}
				onclick={() => {
					void local.perform(pid, { action: 'row.pin', ids: [id], value: String(!task.pinned) });
					close();
				}}
			/>
			<SheetAction
				icon="delete"
				label={line ? 'Delete separator' : 'Delete task'}
				danger
				onclick={() => {
					void local.perform(pid, { action: 'task.delete', ids: [id] });
					close();
				}}
			/>
		{/snippet}
	</NameSheet>
{:else if sheet?.kind === 'move' && local.project(sheet.pid) && find(local.project(sheet.pid)!, sheet.tid)}
	{@const p = local.project(sheet.pid)!}
	{@const { pid, tid } = sheet}
	{@const here = find(p, tid)!}
	<Sheet open label="Move to" onclose={close}>
		<h2 class="text-title-large px-6 pt-5 pb-2">Move to</h2>
		<div class="pb-2">
			{#each moveTargets(p, here) as c (c.id)}
				<button
					type="button"
					class="text-body-large flex h-12 w-full cursor-pointer items-center px-6 text-left hover:bg-on-surface/8 focus-visible:bg-on-surface/12 focus-visible:outline-none"
					onclick={() => {
						void local.perform(pid, { action: 'task.move', ids: [tid], cat: c.id });
						close();
					}}
				>
					{c.name}
				</button>
			{:else}
				<p class="text-body-medium px-6 py-3 text-on-surface-variant">No top-level note yet</p>
			{/each}
		</div>
	</Sheet>
{:else if sheet?.kind === 'deleteCategory' && local.project(sheet.pid) && findCategory(local.project(sheet.pid)!, sheet.cat)}
	{@const p = local.project(sheet.pid)!}
	{@const pid = sheet.pid}
	{@const cat = findCategory(p, sheet.cat)!}
	<Dialog open title={`Delete top-level note “${cat.name}”?`} onclose={close}>
		{deletedWith(cat)}
		{#snippet actions()}
			<TextButton onclick={close}>Cancel</TextButton>
			<TextButton
				danger
				onclick={() => {
					void local.perform(pid, { action: 'category.delete', cat: cat.id });
					close();
				}}
			>
				Delete
			</TextButton>
		{/snippet}
	</Dialog>
{:else if sheet?.kind === 'deleteProject' && local.project(sheet.pid)}
	{@const p = local.project(sheet.pid)!}
	{@const pid = sheet.pid}
	<Dialog open title={`Delete project “${p.name}”?`} onclose={close}>
		{projectDeletedWith(p)} This can't be undone.
		{#snippet actions()}
			<TextButton onclick={close}>Cancel</TextButton>
			<TextButton
				danger
				onclick={() => {
					void local.perform(pid, { action: 'project.delete' });
					close();
				}}
			>
				Delete
			</TextButton>
		{/snippet}
	</Dialog>
{/if}

{#if clash}
	{@const c = clash}
	<Dialog open title={`“${c.taken}” is taken`} onclose={() => c.pick(undefined)}>
		Another top-level note has that name.
		{#snippet actions()}
			<div class="flex flex-col items-end gap-1">
				{#each c.options as o (o.label)}
					<TextButton onclick={() => c.pick(o)}>{o.label}</TextButton>
				{/each}
				<TextButton onclick={() => c.pick(undefined)}>Cancel</TextButton>
			</div>
		{/snippet}
	</Dialog>
{/if}
