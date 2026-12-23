import 'fake-indexeddb/auto';
import { readFileSync } from 'node:fs';
import { describe, expect, it, vi } from 'vitest';
import { nodeCore } from '#lib/core/node.ts';
import type { Core } from '#lib/core/core.ts';
import type { Op, Project } from '#lib/core/types.ts';
import { Local } from '#lib/local.svelte.ts';
import { lines, unshown } from '#lib/model/board.ts';
import { noFilter } from '#lib/model/filter.ts';
import { readProject, separatorAbove, topRows } from '#lib/model/project.ts';
import { openStore } from '#lib/store.ts';

let stores = 0;
let last: Local | undefined;

async function fresh(): Promise<{ local: Local; reopen: () => Promise<Local> }> {
	const name = `test-${stores++}`;
	const core = await nodeCore();
	// One core serves every test: drop what the last one held.
	for (const p of last?.projects ?? []) core.close(p.id);
	const local = await Local.open(core, await openStore(name));
	last = local;
	return {
		local,
		// Another tab: a core holding nothing yet, the same IndexedDB.
		reopen: async () => {
			for (const p of local.projects) core.close(p.id);
			last = await Local.open(core, await openStore(name));
			return last;
		}
	};
}

const ferry = readFileSync(new URL('../../../assets/demo/ferry.json', import.meta.url), 'utf8');
const drag = readFileSync(new URL('../../../testdata/native/drag.json', import.meta.url), 'utf8');

describe('Local', () => {
	it('keeps a created project and its edits through a reload', async () => {
		const { local, reopen } = await fresh();
		const created = await local.perform('', { action: 'project.create', title: 'Ferry' });
		expect(created.status).toBe('applied');
		const pid = created.row!;
		const cat = await local.perform(pid, { action: 'category.add', title: 'Fix' });
		await local.perform(pid, { action: 'task.add', cat: cat.row, title: 'Dock' });

		const again = await reopen();
		expect(again.projects.map((p) => p.name)).toEqual(['Ferry']);
		expect(again.project(pid)?.categories[0].tasks.map((t) => t.title)).toEqual(['Dock']);
	});

	it('answers a refused edit without keeping anything', async () => {
		const { local } = await fresh();
		const pid = (await local.perform('', { action: 'project.create', title: 'Ferry' })).row!;
		const taken = await local.perform('', { action: 'project.create', title: 'ferry' });
		expect(taken.status).toBe('refused');
		expect(taken.msg).toBe('A project with that name already exists');
		expect(local.projects.map((p) => p.id)).toEqual([pid]);
	});

	it('imports a project file and exports it as ordo writes it', async () => {
		const { local, reopen } = await fresh();
		const id = await local.import(ferry);
		const exported = local.export(id)!;
		expect(exported).toContain('\n  "schema": ');
		const titles = (raw: string) => readProject(raw).categories.flatMap((c) => c.tasks.map((t) => t.title));
		// The file's sub-category comes back as a note holding its rows.
		expect(titles(exported).filter((t) => t !== 'docs')).toEqual(titles(ferry));
		expect(titles(exported)).toContain('docs');
		await expect(local.import(ferry)).rejects.toThrow('A project with that name already exists');
		expect((await reopen()).project(id)?.name).toBe(JSON.parse(ferry).name);
	});

	it('moves a project stored with categories to rows when it opens', async () => {
		const name = `test-${stores++}`;
		const core = await nodeCore();
		for (const p of last?.projects ?? []) core.close(p.id);
		const db = await openStore(name);
		const old = JSON.parse(drag) as { id: string; name: string; schema: number };
		expect(old.schema).toBeLessThan(6);
		await db.put('projects', { id: old.id, name: old.name, stamp: '', raw: drag });
		db.close();
		const local = await Local.open(core, await openStore(name));
		last = local;
		const shown = local.project(old.id)!;
		expect(shown.categories.length).toBeGreaterThan(0);
		expect(shown.categories.every((c) => !c.loose)).toBe(true);
		const kept = await (await openStore(name)).get('projects', old.id);
		expect((JSON.parse(kept!.raw) as { schema: number }).schema).toBeGreaterThanOrEqual(6);
		expect(readProject(kept!.raw).categories.map((c) => c.name)).toEqual(shown.categories.map((c) => c.name));
	});

	it('keeps top-level tasks in a group without a header, and adds under it', async () => {
		const { local } = await fresh();
		const pid = (await local.perform('', { action: 'project.create', title: 'Ferry' })).row!;
		const first = (await local.perform(pid, { action: 'task.add', title: 'Loose one' })).row!;
		const note = (await local.perform(pid, { action: 'category.add', title: 'Docs' })).row!;
		const second = (await local.perform(pid, { action: 'task.insert', cat: '', title: 'Loose two', ids: [first] })).row!;
		const groups = local.project(pid)!.categories;
		expect(groups.map((g) => [g.name, !!g.loose, g.tasks.map((t) => t.title)])).toEqual([
			['Top level', true, ['Loose one', 'Loose two']],
			['Docs', false, []]
		]);
		expect(groups[0].last).toBe(second);
		expect(groups[0].next).toBe(note);
		const pinned = await local.perform(pid, { action: 'row.pin', ids: [first], value: 'true' });
		expect(pinned.status).toBe('applied');
		expect(local.project(pid)!.categories[0].tasks.find((t) => t.id === first)?.pinned).toBe(true);
	});

	it('puts a separator right above a top-level note, pinned or not', async () => {
		const { local } = await fresh();
		const pid = (await local.perform('', { action: 'project.create', title: 'Ferry' })).row!;
		for (const title of ['One', 'Two', 'Three']) await local.perform(pid, { action: 'category.add', title, before: '' });
		const tops = () => topRows(local.project(pid)!).map((t) => (t.kind === 'separator' ? `—${t.title}` : t.title));
		const id = (title: string) => topRows(local.project(pid)!).find((t) => t.title === title)!.id;
		for (const op of separatorAbove(local.project(pid)!, id('Two'), 'a', crypto.randomUUID())) await local.perform(pid, op);
		expect(tops()).toEqual(['One', '—a', 'Two', 'Three']);
		await local.perform(pid, { action: 'row.pin', ids: [id('One')], value: 'true' });
		const above = separatorAbove(local.project(pid)!, id('One'), 'b', crypto.randomUUID());
		expect(await local.performAll(pid, above, 'Added a separator')).toBe(true);
		expect(tops()).toEqual(['—b', 'One', '—a', 'Two', 'Three']);
	});

	it('forgets a deleted project', async () => {
		const { local, reopen } = await fresh();
		const pid = (await local.perform('', { action: 'project.create', title: 'Ferry' })).row!;
		await local.perform(pid, { action: 'project.delete' });
		expect(local.projects).toEqual([]);
		expect((await reopen()).projects).toEqual([]);
	});
});

describe('workspaces and order', () => {
	const names = (local: Local) => local.projects.map((p) => p.name);
	const make = async (local: Local, list: string[]) => {
		const id: Record<string, string> = {};
		for (const name of list) id[name] = (await local.perform('', { action: 'project.create', title: name })).row!;
		return id;
	};

	it('lists a pinned project first and keeps it there', async () => {
		const { local, reopen } = await fresh();
		const id = await make(local, ['Alpha', 'Beta', 'Gamma']);
		await local.perform(id.Gamma, { action: 'project.pin', value: 'true' });
		expect(names(local)[0]).toBe('Gamma');
		expect(names(await reopen())[0]).toBe('Gamma');
		await local.perform(id.Gamma, { action: 'project.pin', value: 'false' });
		expect(names(local)).not.toEqual(['Gamma', 'Alpha', 'Beta']);
	});

	it('counts the projects of each workspace, Other last', async () => {
		const { local } = await fresh();
		const id = await make(local, ['Alpha', 'Beta', 'Gamma']);
		await local.perform(id.Alpha, { action: 'project.group', value: 'Perso' });
		await local.perform(id.Gamma, { action: 'project.group', value: ' perso' });
		expect(local.workspaces.map((w) => [w.name, w.count])).toEqual([['Perso', 2], ['Other', 1]]);
	});

	it('remembers the workspace through a reload and lists only its projects', async () => {
		const { local, reopen } = await fresh();
		const id = await make(local, ['Alpha', 'Beta']);
		await local.perform(id.Alpha, { action: 'project.group', value: 'Perso' });
		await local.perform(id.Beta, { action: 'project.group', value: 'Work' });
		await local.setWorkspace('work');
		expect(local.inWorkspace.map((p) => p.name)).toEqual(['Beta']);
		const again = await reopen();
		expect(again.workspace).toBe('work');
		expect(again.inWorkspace.map((p) => p.name)).toEqual(['Beta']);
	});

	it('moves a project the server regrouped into its workspace', async () => {
		const { local } = await fresh();
		const id = await make(local, ['Alpha', 'Beta', 'Gamma']);
		await local.perform(id.Alpha, { action: 'project.group', value: 'Perso' });
		const states = local.projects.map((p) => ({ id: p.id, stamp: 's', data: p.id === id.Gamma ? { ...p, group: 'Perso' } : p }));
		await local.adopt(states, local.outgoing());
		expect(local.workspaces.map((w) => [w.name, w.count])).toEqual([['Perso', 2], ['Other', 1]]);
	});

	it('undoes a batch of ops in one step', async () => {
		const { local } = await fresh();
		const pid = (await local.perform('', { action: 'project.create', title: 'Sprints' })).row!;
		const ids: string[] = [];
		for (const t of ['Sprint 1', 'Sprint 2']) ids.push((await local.perform(pid, { action: 'category.add', title: t }, { quiet: true })).row!);
		const ok = await local.performAll(
			pid,
			[
				{ action: 'category.rename', cat: ids[1], title: 'Sprint 3' },
				{ action: 'category.rename', cat: ids[0], title: 'Sprint 2' }
			],
			'Renamed 2 top-level notes'
		);
		expect(ok).toBe(true);
		const titles = () => local.project(pid)!.categories.map((c) => c.name);
		expect(titles()).toEqual(['Sprint 2', 'Sprint 3']);
		await local.undo();
		expect(titles()).toEqual(['Sprint 1', 'Sprint 2']);
		await local.redo();
		expect(titles()).toEqual(['Sprint 2', 'Sprint 3']);
	});
});

const strip = (p: Project | undefined) =>
	JSON.parse(JSON.stringify(p ?? null, (k, v) => (k === 'updated_at' || k === 'created_at' || k === 'completion_date' ? undefined : v)));

describe('undo and redo', () => {
	it('take back each kind of edit and do it again', async () => {
		const { local } = await fresh();
		const pid = await local.import(ferry);
		const p = () => local.project(pid)!;
		const first = p().categories[0];
		const parent = p().categories.flatMap((c) => c.tasks).find((t) => p().categories.some((c) => c.tasks.some((x) => x.parent_id === t.id)))!;
		const edits: Op[] = [
			{ action: 'task.add', cat: first.id, title: 'New one' },
			{ action: 'task.title', ids: [first.tasks[0].id], title: 'Renamed', base: first.tasks[0].title },
			{ action: 'status.cycle', ids: [first.tasks[0].id] },
			{ action: 'priority.set', ids: [first.tasks[0].id], value: 'high' },
			{ action: 'tag.set', ids: [first.tasks[0].id], value: 'blue' },
			{ action: 'task.shift', ids: [first.tasks[0].id] },
			{ action: 'task.delete', ids: [parent.id] },
			{ action: 'note.add', cat: first.id, title: 'A note' },
			{ action: 'separator.add', cat: first.id, title: '' },
			{ action: 'category.add', title: 'Later' },
			{ action: 'category.rename', cat: first.id, title: 'Renamed cat' },
			{ action: 'category.pin', cat: p().categories[1].id, value: 'true' },
			{ action: 'category.delete', cat: first.id },
			{ action: 'project.rename', title: 'Boat' },
			{ action: 'project.group', value: 'Work' }
		];
		for (const op of edits) {
			const before = strip(p());
			const answer = await local.perform(pid, op, { quiet: true });
			expect(answer.status, op.action).toBe('applied');
			const after = strip(p());
			expect(await local.undo(), op.action).toBe(true);
			expect(strip(p()), `undo ${op.action}`).toEqual(before);
			expect(await local.redo(), op.action).toBe(true);
			expect(strip(p()), `redo ${op.action}`).toEqual(after);
		}
		expect(await local.undo()).toBe(true);
		expect(p().group ?? '').toBe('');
	});

	it('takes a created project back and brings it again', async () => {
		const { local } = await fresh();
		const pid = (await local.perform('', { action: 'project.create', title: 'Ferry' })).row!;
		await local.undo();
		expect(local.projects).toEqual([]);
		await local.redo();
		expect(local.project(pid)?.name).toBe('Ferry');
	});

	it('offers an Undo with what an edit says', async () => {
		const { local } = await fresh();
		const pid = await local.import(ferry);
		const id = local.project(pid)!.categories[0].tasks[0].id;
		await local.perform(pid, { action: 'task.delete', ids: [id] });
		expect(local.snack?.msg).toBeTruthy();
		expect(local.snack?.action?.label).toBe('Undo');
		local.snack!.action!.run();
		await vi.waitFor(() => expect(local.project(pid)!.categories[0].tasks[0].id).toBe(id));
	});
});

describe('a shift', () => {
	it('steps over the rows the list hides, a hidden section as one row, and queues where it landed', async () => {
		const { local } = await fresh();
		const pid = await local.import(drag);
		const todo = { ...noFilter, statuses: ['todo'] };
		const inbox = () => local.project(pid)!.categories[0].tasks.map((t) => t.title);
		const id = (title: string) => local.project(pid)!.categories[0].tasks.find((t) => t.title === title)!.id;
		const shift = (title: string, up: boolean) =>
			local.perform(pid, { action: 'task.shift', ids: [id(title)], up }, { quiet: true, hidden: unshown(local.project(pid)!, lines(local.project(pid)!, todo)) });
		const start = inbox();
		expect(start).toEqual(['Plan the trip', 'Done', 'Book the ferry', 'Pack the bags', 'Next', 'Call the bank', 'Renew passport']);
		for (const [title, up, want] of [
			['Call the bank', true, ['Plan the trip', 'Done', 'Book the ferry', 'Pack the bags', 'Call the bank', 'Next', 'Renew passport']],
			['Call the bank', true, ['Plan the trip', 'Call the bank', 'Done', 'Book the ferry', 'Pack the bags', 'Next', 'Renew passport']]
		] as const) {
			expect((await shift(title, up)).queue?.action).toBe('task.place');
			expect(inbox(), `${up ? 'K' : 'J'} on ${title}`).toEqual(want);
		}
		await local.undo();
		await local.undo();
		expect(inbox()).toEqual(start);
		for (const [title, up, want] of [
			['Plan the trip', false, ['Done', 'Book the ferry', 'Pack the bags', 'Plan the trip', 'Next', 'Call the bank', 'Renew passport']],
			['Done', true, ['Done', 'Plan the trip', 'Book the ferry', 'Pack the bags', 'Next', 'Call the bank', 'Renew passport']],
			['Done', false, ['Plan the trip', 'Book the ferry', 'Pack the bags', 'Next', 'Done', 'Call the bank', 'Renew passport']]
		] as const) {
			expect((await shift(title, up)).status).toBe('applied');
			expect(inbox(), `${up ? 'K' : 'J'} on ${title}`).toEqual(want);
			await local.undo();
			expect(inbox()).toEqual(start);
		}
		await local.perform(pid, { action: 'task.shift', ids: [id('Plan the trip')] }, { quiet: true });
		expect(inbox(), 'with nothing hidden, one row').toEqual(['Done', 'Plan the trip', 'Book the ferry', 'Pack the bags', 'Next', 'Call the bank', 'Renew passport']);
	});
});

describe('views and images', () => {
	it('keeps folds and the filter through a reload', async () => {
		const { local, reopen } = await fresh();
		const pid = await local.import(ferry);
		const cat = local.project(pid)!.categories[0].id;
		await local.setFolded(pid, cat, true);
		await local.setFilter(pid, { ...noFilter, statuses: ['todo'], priorities: [''] });
		await local.setCurrent(pid);
		const again = await reopen();
		expect(again.view(pid).folds).toEqual([cat]);
		expect(again.view(pid).filter.priorities).toEqual(['']);
		expect(again.current).toBe(pid);
	});

	it('keeps an attached image under its hash and refuses what is not one', async () => {
		const { local } = await fresh();
		const pid = await local.import(ferry);
		const tid = local.project(pid)!.categories[0].tasks[0].id;
		const png = new Uint8Array([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 1, 2, 3]);
		const answer = await local.attach(pid, tid, [new File([png], 'Screen shot.png', { type: 'image/png' })]);
		expect(typeof answer === 'string' ? answer : answer.status).toBe('applied');
		const description = local.project(pid)!.categories[0].tasks[0].description ?? '';
		expect(description).toMatch(/!\[Screen shot\]\(attachments\/[0-9a-f]{32}\.png\)$/);
		expect(await local.attach(pid, tid, [new File(['hello'], 'a.txt')])).toBe('Only png, jpeg, gif and webp images can be attached');
	});
});

describe('Core', () => {
	it('refuses a file a newer ordo wrote', async () => {
		const core: Core = await nodeCore();
		expect(() => core.open('{"schema": 99, "id": "p9", "name": "x", "categories": []}')).toThrow(/newer ordo/);
	});
});
