<script lang="ts">
	import { untrack } from 'svelte';
	import type { Category, Op, Task } from '#lib/core/types.ts';
	import { page } from '$app/state';
	import type { Local } from '#lib/local.svelte.ts';
	import { taskVisible } from '#lib/model/filter.ts';
	import { noteGroups, priorities, priorityLabel, priorityTone, tagLabel, tags, TOP_LEVEL } from '#lib/model/project.ts';
	import { app } from '#lib/paths.ts';
	import Chip from './Chip.svelte';
	import Icon from './Icon.svelte';
	import IconButton from './IconButton.svelte';
	import LineField from './LineField.svelte';
	import Menu from './Menu.svelte';
	import MenuItem from './MenuItem.svelte';
	import Sheet from './Sheet.svelte';
	import TagDot from './TagDot.svelte';
	import { priorityIcon } from './icons';
	import { gotoInPlace, ui } from './ui.svelte';

	// The phone's add sheet: a title, then the category, details, priority and colour, each one tap away.
	let { local, pid: shownPid, cat: initialCat, after: initialAfter, onclose }: { local: Local; pid: string; cat: string; after?: string; onclose: () => void } =
		$props();

	// Its save outlives the sheet when Esc closes it mid-save.
	const pid = untrack(() => shownPid);

	const project = $derived(local.project(pid)!);
	let title = $state('');
	let details: string | undefined = $state();
	let cat = $state(untrack(() => initialCat));
	let after = $state(untrack(() => initialAfter ?? ''));
	let priority = $state('');
	let tag = $state('');
	let menu = $state('');
	let field: HTMLTextAreaElement | undefined = $state();
	let anchors: Record<string, HTMLElement | undefined> = $state({});

	const notes = $derived(noteGroups(project));
	// Any other place, a run of top-level rows included, is the top level.
	const note = $derived(notes.find((c) => c.id === cat));
	const place = $derived(note ?? ({ id: '', name: TOP_LEVEL } as Category));
	const hidden = $derived(!taskVisible(local.view(pid).filter, { id: '', title: '', status: 'todo', priority, tag_color: tag } as Task, place));

	const blocked = 'Clear the filter to add a task here';
	// The last row added at the top level, which closing the sheet shows: under it until then.
	let placed: { row: string; title: string; step: Local['lastStep'] } | undefined;

	$effect(() => {
		field?.focus();
	});

	// One after the other: leaving while a row is still writing waits for it.
	let saving = Promise.resolve(true);
	const save = () => (saving = saving.then(write, write));

	async function write(): Promise<boolean> {
		const text = title.replace(/\s+/g, ' ').trim();
		const into = note;
		if (text === '') return true;
		if (hidden) return false;
		title = '';
		const row = crypto.randomUUID();
		// A note takes it first and the top level last, unless it goes under the row added before.
		const ops: Op[] = [
			!into && !after
				? { action: 'task.add', new: row, title: text }
				: { action: 'task.insert', new: row, cat: into?.id ?? '', ids: after ? [after] : [], title: text }
		];
		if (details?.trim()) ops.push({ action: 'task.description', ids: [row], text: details.trim(), base: '' });
		if (priority) ops.push({ action: 'priority.set', ids: [row], value: priority });
		if (tag) ops.push({ action: 'tag.set', ids: [row], value: tag });
		if (!(await local.performAll(pid, ops, ''))) {
			title = text;
			return false;
		}
		after = row;
		details = undefined;
		if (!into) placed = { row, title: text, step: local.lastStep };
		if (into) await local.setFolded(pid, into.id, false);
		ui.cursor = 't:' + row;
		return true;
	}

	async function leave() {
		// The filter refuses the row: the sheet still closes, and says why it wasn't added.
		if (hidden && title.trim() !== '') local.say(blocked);
		else if (!(await save())) return;
		onclose();
		if (placed) show(placed);
	}

	function show({ row, title, step }: NonNullable<typeof placed>) {
		ui.searching = false;
		ui.query = '';
		ui.jump = 't:' + row;
		if (page.url.searchParams.get('vue') === 'grille') void gotoInPlace(app(`/p/${pid}`));
		local.say(`Added “${title}” at the top level`, step);
	}
</script>

<Sheet open label="New task" onclose={leave}>
	<form
		class="pt-2 pb-1"
		onsubmit={(e) => {
			e.preventDefault();
			void save();
		}}
	>
		<LineField bind:el={field} bind:value={title} placeholder="New task" aria-label="New task" class="text-title-medium w-full px-4" />
		{#if hidden}
			<p class="text-body-small px-4 text-error">{blocked}</p>
		{/if}
		{#if details !== undefined}
			<!-- svelte-ignore a11y_autofocus -->
			<textarea
				bind:value={details}
				placeholder="Add a description"
				aria-label="Description"
				rows="2"
				autofocus
				class="text-body-large wide:text-body-medium field-sizing-content max-h-40 w-full resize-none bg-transparent px-4 py-2 outline-none placeholder:text-on-surface-variant"
			></textarea>
		{/if}
		<div class="flex items-center gap-1 px-2">
			<div class="flex min-w-0 flex-1 items-center">
				<span bind:this={anchors.cat} class="ml-2 inline-flex min-w-0">
					<Chip label={place.name} trailing="expandMore" name="Place" onclick={() => (menu = menu === 'cat' ? '' : 'cat')} />
				</span>
				{#if details === undefined}
					<IconButton icon="notes" label="Description" onclick={() => (details = '')} />
				{/if}
				<span bind:this={anchors.priority} class="inline-flex">
					{#if priority === ''}
						<IconButton icon="flag" label="Priority" onclick={() => (menu = 'priority')} />
					{:else}
						<span class="mx-1"><Chip icon={priorityIcon(priority)} tone={priorityTone(priority)} name="Priority" label="" onclick={() => (menu = 'priority')} /></span>
					{/if}
				</span>
				<span bind:this={anchors.tag} class="inline-flex">
					{#if tag === ''}
						<IconButton icon="palette" label="Colour" onclick={() => (menu = 'tag')} />
					{:else}
						<span class="mx-1"><Chip {tag} name="Colour" label="" onclick={() => (menu = 'tag')} /></span>
					{/if}
				</span>
			</div>
			<button
				class="text-label-large h-10 cursor-pointer rounded-full px-3 text-primary hover:bg-primary/8 disabled:cursor-default disabled:text-on-surface/38 disabled:hover:bg-transparent"
				disabled={title.trim() === '' || hidden}
			>
				Save
			</button>
		</div>
	</form>
	<Menu open={menu === 'cat'} onclose={() => (menu = '')} anchor={anchors.cat} label="Place">
		{#each [{ id: '', name: TOP_LEVEL }, ...notes] as c (c.id)}
			<MenuItem
				label={c.name}
				checked={c.id === place.id}
				onclick={() => {
					if (c.id !== place.id) after = '';
					cat = c.id;
					menu = '';
					field?.focus();
				}}
			/>
		{/each}
	</Menu>
	<Menu open={menu === 'priority'} onclose={() => (menu = '')} anchor={anchors.priority} label="Priority">
		{#each priorities as p (p)}
			<MenuItem
				label={priorityLabel(p)}
				checked={p === priority}
				onclick={() => {
					priority = p;
					menu = '';
					field?.focus();
				}}
			>
				{#snippet leading()}<Icon name={priorityIcon(p)} class={['size-6', { up: 'text-mark-up', down: 'text-mark-down', '': 'text-on-surface-variant' }[priorityTone(p)]]} />{/snippet}
			</MenuItem>
		{/each}
	</Menu>
	<Menu open={menu === 'tag'} onclose={() => (menu = '')} anchor={anchors.tag} label="Colour">
		{#each ['', ...tags] as t (t)}
			<MenuItem
				label={tagLabel(t)}
				checked={t === tag}
				onclick={() => {
					tag = t;
					menu = '';
					field?.focus();
				}}
			>
				{#snippet leading()}{#if t}<TagDot color={t} class="size-3" />{/if}{/snippet}
			</MenuItem>
		{/each}
	</Menu>
</Sheet>
