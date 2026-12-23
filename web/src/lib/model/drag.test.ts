import { readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';
import { nodeCore } from '#lib/core/node.ts';
import type { Category, Project, Status, Task } from '#lib/core/types.ts';
import { lines as boardLines, type Line } from './board';
import { carried, depthAt, dropPlace, entered, holds, placeOp, reach, slotAllowed, type Moving } from './drag';
import { active, noFilter, type Filter } from './filter';
import { readProject } from './project';

function task(id: string, o: { status?: Status; parent?: string; kind?: Task['kind'] } = {}): Task {
	return { id, parent_id: o.parent, title: id, status: o.status ?? 'todo', kind: o.kind, created_at: '', updated_at: '' };
}

function cat(id: string, name: string, tasks: Task[] = []): Category {
	return { id, name, created_at: '', tasks };
}

const statuses = (...s: string[]): Filter => ({ ...noFilter, statuses: s });

const at = (order: Line[], key: string) => order.findIndex((l) => l.key === key);

/** The lines left once the line is lifted with the rows drawn under it. */
function without(lines: Line[], key: string): [Line[], Line[]] {
	const group = carried(lines, key);
	return [lines.filter((l) => !group.includes(l)), group];
}

/** The list with the line lifted from it and set down at slot. */
function placed(lines: Line[], key: string, slot: number): Line[] {
	const [others, group] = without(lines, key);
	expect(slotAllowed(others, slot, group[0] as Moving), `${key} at ${slot}`).toBe(true);
	return [...others.slice(0, slot), ...group, ...others.slice(slot)];
}

/** The line dragged onto another: below it going down, above it going up, and above the lines that count a category's rows when that one is a header. */
function drag(lines: Line[], id: string, over: string): Line[] {
	const key = 't:' + id;
	const [others] = without(lines, key);
	const t = at(others, over);
	if (at(lines, over) > at(lines, key)) return placed(lines, key, t + 1);
	let slot = t;
	if (others[t].kind === 'header') while (slot > 0 && (others[slot - 1].kind === 'hidden' || others[slot - 1].kind === 'empty')) slot--;
	return placed(lines, key, slot);
}

const block = (order: Line[], id: string) => order.find((l) => l.key === 't:' + id) as Moving;

function drop(lines: Line[], id: string, over: string, depth?: number) {
	const d = dropPlace(drag(lines, id, over), block(lines, id), lines, depth);
	return d && placeOp(d);
}

const place = (id: string, cat: string, before: string, parent?: string) => ({ action: 'task.place', ids: [id], cat, ...(parent && { parent }), before });
const row = (id: string) => 't:' + id;
const header = (id: string) => 'c:' + id;

// Feature [a, b (b1 (b11)), separator, c], UI [d], Fix [e, f done], an empty category, Docs [g done, h].
const project: Project = {
	id: 'p',
	name: 'P',
	created_at: '',
	updated_at: '',
	categories: [
		cat('feat', 'Feature', [task('a'), task('b'), task('b1', { parent: 'b' }), task('b11', { parent: 'b1' }), task('sep', { kind: 'separator' }), task('c')]),
		cat('ui', 'UI', [task('d')]),
		cat('fix', 'Fix', [task('e'), task('f', { status: 'completed' })]),
		cat('empty', 'Empty'),
		cat('docs', 'Docs', [task('g', { status: 'completed' }), task('h')])
	]
};

const lines = (filter: Filter = noFilter, folds: string[] = []) => boardLines(project, filter, { folds: new Set(folds) });

// Inbox [p, —done, b done, k done, —next, c, r], Work [w, v, —later, o done], Home [f], Loose [a, x done, y, z].
const sections: Project = {
	...project,
	categories: [
		cat('inbox', 'Inbox', [
			task('p'),
			task('done', { kind: 'separator' }),
			task('b', { status: 'completed' }),
			task('k', { status: 'completed' }),
			task('next', { kind: 'separator' }),
			task('c'),
			task('r')
		]),
		cat('work', 'Work', [task('w'), task('v'), task('later', { kind: 'separator' }), task('o', { status: 'completed' })]),
		cat('home', 'Home', [task('f')]),
		cat('loose', 'Loose', [task('a'), task('x', { status: 'completed' }), task('y'), task('z')])
	]
};

describe('dropPlace', () => {
	it('lands above the next row under the header above it', () => {
		const all = lines();
		for (const [name, [id, over], want] of [
			['down by one, past the rows under it', ['a', row('b11')], place('a', 'feat', 'sep')],
			['up by one', ['f', row('e')], place('f', 'fix', 'e')],
			['first under its header', ['c', row('a')], place('c', 'feat', 'a')],
			['last above the next header', ['a', row('c')], place('a', 'feat', '')],
			['above a separator', ['c', row('sep')], place('c', 'feat', 'sep')],
			['a dragged separator', ['sep', row('a')], place('sep', 'feat', 'a')],
			['a row with the rows under it', ['b', row('a')], place('b', 'feat', 'a')],
			['past a header going down: first of the next category', ['c', header('ui')], place('c', 'ui', 'd')],
			['past a header going up: last of the previous one', ['e', header('fix')], place('e', 'ui', '')],
			['into an empty category from above', ['f', header('empty')], place('f', 'empty', '')],
			['into an empty category from below', ['g', header('docs')], place('g', 'empty', '')]
		] as const) {
			expect(drop(all, id, over), name).toEqual(want);
		}
	});

	it('lands under the row above at the depth it is dropped', () => {
		const all = lines();
		for (const [name, [id, over, depth], want] of [
			['down under the row above', ['a', row('b11'), 1], place('a', 'feat', 'sep', 'b')],
			['down under the deepest', ['a', row('b11'), 2], place('a', 'feat', 'sep', 'b1')],
			['down under the last row', ['a', row('c'), 1], place('a', 'feat', '', 'c')],
			['up out of its parent', ['b11', row('a'), 0], place('b11', 'feat', 'a')],
			['across a header under its first row', ['a', header('ui'), 0], place('a', 'ui', 'd')]
		] as const) {
			expect(drop(all, id, over, depth), name).toEqual(want);
		}
		const b11 = block(all, 'b11');
		expect(dropPlace(all, b11, all, 1), 'out by one, in place').toEqual({ id: 'b11', cat: 'feat', parent: 'b', before: 'sep', unfold: false });
		expect(dropPlace(all, b11, all, 0), 'out to the top').toEqual({ id: 'b11', cat: 'feat', parent: '', before: 'sep', unfold: false });
		expect(dropPlace(all, block(all, 'c'), all, 0), 'nothing for the depth it had').toBeUndefined();
	});

	it('reaches from the row below’s depth to one under the row above', () => {
		const all = lines();
		const [others] = without(all, row('a'));
		const a = block(all, 'a');
		const slot = (key: string) => at(others, key);
		expect(reach(others, slot(row('b1')), a), 'the row below keeps its parent').toEqual([1, 1]);
		expect(reach(others, slot(row('sep')), a)).toEqual([0, 3]);
		expect(reach(others, slot(row('c')), a), 'not under a separator').toEqual([0, 0]);
		expect(reach(others, slot(row('b1')), block(all, 'sep')), 'a separator stays top-level').toBeUndefined();
		expect(depthAt(others, slot(row('sep')), a, 30, 24)).toBe(1);
		expect(depthAt(others, slot(row('sep')), a, 200, 24)).toBe(3);
		expect(depthAt(others, slot(row('b1')), a, -100, 24)).toBe(1);
		const folded = lines(noFilter, ['b']);
		const [shut] = without(folded, row('a'));
		expect(reach(shut, at(shut, row('sep')), block(folded, 'a')), 'not under a folded row').toEqual([0, 0]);
		expect(carried(all, row('b')).map((l) => l.key)).toEqual([row('b'), row('b1'), row('b11')]);
		expect(carried(all, row('b1')).map((l) => l.key)).toEqual([row('b1'), row('b11')]);
		expect(holds(all, block(all, 'b1'))).toEqual(['b1', 'b11', 'b']);
	});

	it('never takes a slot above the first header nor below a line that counts rows', () => {
		for (const all of [lines(statuses('todo')), boardLines(sections, statuses('todo'))]) {
			expect(all.some((l) => l.kind === 'hidden') && all.some((l) => l.kind === 'empty' || l.kind === 'section')).toBe(true);
			const others = all.filter((l) => l.key !== row('e') && l.key !== row('c'));
			const lifted = all.find((l) => l.key === row('e') || l.key === row('c')) as Moving;
			for (let s = 0; s <= others.length; s++) {
				const above = others[s - 1];
				expect(slotAllowed(others, s, lifted), String(s)).toBe(s > 0 && (above.kind === 'header' || above.kind === 'row' || above.kind === 'section'));
			}
		}
	});

	it('sends nothing for a drop where the block was lifted', () => {
		const all = lines();
		expect(dropPlace(all, block(all, 'a'), all)).toBeUndefined();
		const there = drag(all, 'a', row('b11'));
		const back = drag(there, 'a', row('b'));
		expect(back.map((l) => l.key)).toEqual(all.map((l) => l.key));
		expect(dropPlace(back, block(back, 'a'), all)).toBeUndefined();
		expect(dropPlace(there, block(there, 'a'), there), 'measured against what the lift showed').toBeUndefined();
	});

	it('under a filter keeps the hidden line last of its category', () => {
		const all = lines(statuses('todo'));
		const down = drag(all, 'e', header('empty'));
		expect(dropPlace(down, block(down, 'e'), all)).toEqual({ id: 'e', cat: 'empty', parent: '', before: '', unfold: false });
		expect(down.slice(at(down, header('fix')), at(down, header('docs')) + 1).map((l) => l.key), 'No tasks keeps its place under the row').toEqual([
			header('fix'),
			'h:fix',
			header('empty'),
			row('e'),
			'n:empty',
			header('docs')
		]);
		expect(entered(down)).toEqual(new Set(['n:empty']));
		const up = drag(down, 'e', header('empty'));
		expect(up.slice(at(up, header('fix')), at(up, header('empty')) + 1).map((l) => l.key)).toEqual([header('fix'), row('e'), 'h:fix', header('empty')]);
		expect(dropPlace(up, block(up, 'e'), all)).toBeUndefined();
		expect(entered(up)).toEqual(new Set());
		const last = drag(all, 'h', header('docs'));
		expect(dropPlace(last, block(last, 'h'), all)).toMatchObject({ cat: 'empty', before: '' });
		expect(last.slice(-5).map((l) => l.key)).toEqual([header('empty'), row('h'), 'n:empty', header('docs'), 'h:docs']);
	});

	it('under a filter takes a hidden section’s line for one row', () => {
		const all = boardLines(sections, statuses('todo'));
		expect(all.filter((l) => l.kind === 'section').map((l) => l.key)).toEqual([row('done'), row('later')]);
		for (const [name, [id, over], want] of [
			['up onto a separator: at the end of the hidden section above it, as K', ['c', row('next')], place('c', 'inbox', 'next')],
			['up onto the line: above its separator, as K again', ['c', row('done')], place('c', 'inbox', 'done')],
			['down onto the line: at the end of its section, as J', ['p', row('done')], place('p', 'inbox', 'next')],
			['down to the last row: above the hidden tail', ['w', row('v')], place('w', 'work', 'later')],
			['up past a header: under the hidden tail’s line, at its end', ['f', header('home')], place('f', 'work', '')],
			['up past hidden rows: as K, right above the next row', ['z', row('y')], place('z', 'loose', 'y')],
			['down past hidden rows: as J, right below the last row', ['a', row('y')], place('a', 'loose', 'z')],
			['first under its header', ['r', row('p')], place('r', 'inbox', 'p')],
			['the line up: its separator alone, as K', ['done', row('p')], place('done', 'inbox', 'p')],
			['the line down: its separator alone, as J', ['done', row('next')], place('done', 'inbox', 'c')],
			['the line up past a header: last of the category above', ['later', header('work')], place('later', 'inbox', '')]
		] as const) {
			expect(drop(all, id, over), name).toEqual(want);
		}
	});

	it('under a filter drops among a revealed section’s rows as among the others', () => {
		const all = boardLines(sections, statuses('todo'), { peek: 'done' });
		expect(all.find((l) => l.key === row('done'))).toMatchObject({ kind: 'section', count: 2, revealed: true });
		for (const [name, [id, over], want] of [
			['up onto the first revealed row: right under the line', ['c', row('b')], place('c', 'inbox', 'b')],
			['down onto the line: right under it', ['p', row('done')], place('p', 'inbox', 'b')],
			['down past the revealed rows', ['p', row('k')], place('p', 'inbox', 'next')],
			['up onto the line: above its separator', ['c', row('done')], place('c', 'inbox', 'done')]
		] as const) {
			expect(drop(all, id, over), name).toEqual(want);
		}
	});

	it('below a folded header lands first there and unfolds it', () => {
		const all = lines(noFilter, ['fix']);
		const down = drag(all, 'c', header('fix'));
		expect(dropPlace(down, block(down, 'c'), all)).toEqual({ id: 'c', cat: 'fix', parent: '', before: 'e', unfold: true });
		const up = drag(all, 'h', header('empty'));
		expect(dropPlace(up, block(up, 'h'), all)).toMatchObject({ cat: 'fix', before: 'e' });
	});

	it('below a folded row lands past the rows it hides', () => {
		const all = lines(noFilter, ['b']);
		expect(all.find((l) => l.key === row('b'))).toMatchObject({ row: { folded: true } });
		expect(all.some((l) => l.key === row('b1'))).toBe(false);
		expect(drop(all, 'a', row('b'))).toEqual(place('a', 'feat', 'sep'));
	});
});

type View = { name: string; filter?: Filter; peek?: string; folds?: string[] };

const todo = statuses('todo');

// Sections the filters hide whole: at a category's head, in its middle, at its tail; an empty category, a
// separator and a note shown by their own tag, a note holding rows.
const fixtures: Record<string, View[]> = {
	'seed.json': [
		{ name: 'all' },
		{ name: 'todo', filter: todo },
		{ name: 'a peek', filter: todo, peek: 'cccccccc-0000-4000-8000-000000000019' },
		{ name: 'one category', filter: { ...noFilter, categories: ['cccccccc-0000-4000-8000-000000000008'] } },
		{ name: 'folded categories', folds: ['cccccccc-0000-4000-8000-000000000012', 'cccccccc-0000-4000-8000-000000000019'] },
		{ name: 'a folded row', folds: ['aaaaaaaa-0000-4000-8000-000000000001'] }
	],
	'drag.json': [
		{ name: 'all' },
		{ name: 'todo', filter: todo },
		{ name: 'open', filter: statuses('todo', 'in_progress') },
		{ name: 'green', filter: { ...noFilter, tags: ['green'] } },
		{ name: 'blue', filter: { ...noFilter, tags: ['blue'] } },
		{ name: 'a peek', filter: todo, peek: 'cccccccc-0000-4000-8000-000000000010' },
		{ name: 'a revealed section', filter: todo, peek: 'dddddddd-0000-4000-8000-000000000012' },
		{ name: 'a revealed section with a note', filter: todo, peek: 'dddddddd-0000-4000-8000-000000000004' },
		{ name: 'one category', filter: { ...noFilter, categories: ['cccccccc-0000-4000-8000-000000000018'] } },
		{ name: 'folded categories', folds: ['cccccccc-0000-4000-8000-000000000031', 'cccccccc-0000-4000-8000-000000000010'] },
		{ name: 'a folded note', folds: ['cccccccc-0000-4000-8000-000000000034'] }
	]
};

const shape = (order: Line[]) => order.filter((l) => l.kind === 'header' || l.kind === 'row' || l.kind === 'section').map((l) => l.key + (l.kind === 'row' && l.row.depth ? '>' + l.row.depth : ''));

const names = (order: Line[]) =>
	order.map((l) =>
		l.kind === 'header' ? `[${l.category.name}]` : l.kind === 'row' ? '  '.repeat(l.row.depth) + l.row.task.title : l.kind === 'section' ? `${l.row.task.title}·${l.count}` : l.key[0]
	);

describe('a top-level row dragged', () => {
	const line: Category['tasks'][number] = task('rule', { kind: 'separator' });
	const run = (id: string, tasks: Task[], next?: string): Category => ({ id: 'loose-' + id, name: 'Top level', created_at: '', tasks, loose: true, last: tasks.at(-1)!.id, next });
	const mixed: Project = { ...project, categories: [run('x', [task('x'), task('y')], 'docs'), cat('docs', 'Docs', [task('g')]), run('rule', [line], 'ui'), cat('ui', 'UI', [task('d')])] };
	const all = () => boardLines(mixed, noFilter);
	/** Where the lifted line may be set down, named by the line it lands above. */
	const slots = (id: string) => {
		const [others, group] = without(all(), 't:' + id);
		const open: string[] = [];
		for (let s = 0; s <= others.length; s++) if (slotAllowed(others, s, group[0] as Moving)) open.push(others[s]?.key ?? 'end');
		return open;
	};

	it('has every slot between two notes, above the first and at the end, and none inside a note', () => {
		expect(slots('rule')).toEqual(['t:x', 't:y', 'c:docs', 'c:ui', 'end']);
		expect(slots('x')).toEqual(['t:y', 'c:docs', 't:rule', 'c:ui', 'end']);
	});

	it('keeps to the top level wherever it lands', () => {
		const at = (key: string) => {
			const [others, group] = without(all(), 't:rule');
			const slot = key === 'end' ? others.length : others.findIndex((l) => l.key === key);
			return dropPlace([...others.slice(0, slot), ...group, ...others.slice(slot)], group[0] as Moving, all());
		};
		expect(at('t:x')).toEqual({ id: 'rule', cat: '', parent: '', before: 'x', unfold: false });
		expect(at('c:docs')).toEqual({ id: 'rule', cat: '', parent: '', before: 'docs', unfold: false });
		expect(at('end')).toEqual({ id: 'rule', cat: '', parent: '', before: '', unfold: false });
		expect(at('c:ui'), 'where it was').toBeUndefined();
	});

	it('stays on its side of the pinned rows', () => {
		const pinned: Project = { ...mixed, categories: [run('x', [{ ...task('x'), pinned: true }], 'docs'), ...mixed.categories.slice(1)] };
		const lines = boardLines(pinned, noFilter);
		const [others, group] = without(lines, 't:rule');
		expect(slotAllowed(others, 0, group[0] as Moving), 'unpinned above the pinned').toBe(false);
		const [rest, kept] = without(lines, 't:x');
		expect(rest.map((_, s) => rest[s].key).filter((_, s) => slotAllowed(rest, s, kept[0] as Moving)), 'the pinned, nowhere but back').toEqual(['c:docs']);
	});
});

describe('a drop in a group without a header', () => {
	const loose: Category = { id: 'loose-x', name: 'Top level', created_at: '', tasks: [task('x'), task('y'), task('z')], loose: true, last: 'z', next: 'docs' };
	const tidy: Project = { ...project, categories: [loose, cat('docs', 'Docs', [task('g')])] };

	it('sends the top level as its scope, and the next note for the end of the run', () => {
		const all = boardLines(tidy, noFilter);
		expect(drop(all, 'x', row('z'))).toEqual({ action: 'task.place', ids: ['x'], cat: '', before: 'docs' });
		expect(drop(all, 'z', row('x'))).toEqual({ action: 'task.place', ids: ['z'], cat: '', before: 'x' });
	});
});

describe('a drop through the core', () => {
	it('takes every row under the lifted one with it', async () => {
		const core = await nodeCore();
		const at = '2026-01-01T00:00:00Z';
		const stamped = { ...project, schema: 2, created_at: at, updated_at: at };
		stamped.categories = project.categories.map((c) => ({ ...c, created_at: at, tasks: c.tasks.map((t) => ({ ...t, created_at: at, updated_at: at })) }));
		const pid = core.open(JSON.stringify(stamped));
		const answer = core.perform(pid, drop(lines(), 'b', header('ui'))!);
		const after = readProject(core.project(pid)!);
		core.close(pid);
		expect(answer.status).toBe('applied');
		const rows = (c: number) => after.categories[c].tasks.map((t) => [t.id, t.parent_id ?? '']);
		expect(rows(0)).toEqual([['a', ''], ['sep', ''], ['c', '']]);
		expect(rows(1)).toEqual([['b', ''], ['b1', 'b'], ['b11', 'b1'], ['d', '']]);
		expect(shape(boardLines(after, noFilter)).slice(0, 9)).toEqual([header('feat'), row('a'), row('sep'), row('c'), header('ui'), row('b'), row('b1') + '>1', row('b11') + '>2', row('d')]);
	});

	it('lands every row on every slot of the fixtures where it was shown', async () => {
		const core = await nodeCore();
		const failures: string[] = [];
		let drops = 0;
		for (const [file, views] of Object.entries(fixtures)) {
			const raw = readFileSync(new URL(`../../../../testdata/native/${file}`, import.meta.url), 'utf8');
			const read = core.open(raw);
			const project = readProject(core.project(read)!);
			core.close(read);
			for (const v of views) {
				const filter = v.filter ?? noFilter;
				const folds = new Set(v.folds ?? []);
				const all = boardLines(project, filter, { peek: v.peek, folds });
				for (const b of all) {
					if (b.kind !== 'row' && b.kind !== 'section') continue;
					const [others, group] = without(all, b.key);
					for (let s = 0; s <= others.length; s++) {
						const [low, high] = reach(others, s, b) ?? [1, 0];
						for (let depth = low; depth <= high; depth++) {
							const by = depth - (b.kind === 'row' ? b.row.depth : 0);
							const moved = group.map((l) => (l.kind === 'row' ? { ...l, row: { ...l.row, depth: l.row.depth + by } } : l));
							const order = [...others.slice(0, s), ...moved, ...others.slice(s)];
							const what = `${file} ${v.name}: ${b.row.task.title} at ${s}, depth ${depth}`;
							const d = dropPlace(order, b, all, depth);
							if (shape(order).join() === shape(all).join()) {
								if (d) failures.push(`${what}: sends ${JSON.stringify(placeOp(d))} for an order it didn't change`);
								continue;
							}
							if (!d) {
								failures.push(`${what}: sends nothing`);
								continue;
							}
							drops++;
							const pid = core.open(raw);
							const answer = core.perform(pid, placeOp(d));
							const after = readProject(core.project(pid)!);
							core.close(pid);
							if (answer.status !== 'applied') {
								failures.push(`${what}: answered ${answer.status}`);
								continue;
							}
							const held = new Set(active(filter) ? holds(all, b) : []);
							const edited = boardLines(after, filter, { peek: v.peek, held, folds: d.unfold ? new Set([...folds].filter((f) => f !== d.cat)) : folds });
							const was = shape(order);
							const lifted = new Set(group.map((l) => l.key));
							// A peek shows the rows a drop takes out of a hidden section's run, and no longer those it puts in one.
							const peeked = (ls: Line[]) => shape(ls.filter((l) => l.kind === 'row' && l.row.muted && !lifted.has(l.key)));
							const came = new Set(peeked(edited).filter((key) => !was.includes(key)));
							const landedAll = shape(edited).filter((key) => !came.has(key));
							const gone = new Set(peeked(order).filter((key) => !landedAll.includes(key)));
							const shown = was.filter((key) => !gone.has(key));
							const landed = d.unfold ? landedAll.filter((key) => shown.includes(key)) : landedAll;
							const above = (keys: string[]) => keys[keys.findIndex((k) => k === b.key || k.startsWith(b.key + '>')) - 1];
							if (landed.join() !== shown.join() || above(landedAll) !== above(shown)) {
								failures.push(`${what}: shown ${names(order.filter((l) => shown.includes(shape([l])[0])))}, landed ${names(edited.filter((l) => shape([l]).length > 0))}`);
							}
						}
					}
				}
			}
		}
		const views = Object.groupBy(failures, (f) => f.slice(0, f.indexOf(':')));
		expect(Object.entries(views).flatMap(([, fs]) => fs!.slice(0, 3)), `${failures.length} of ${drops} drops: ${Object.entries(views).map(([v, fs]) => `${v} ${fs!.length}`).join(', ')}`).toEqual([]);
		expect(drops).toBeGreaterThan(1000);
	}, 240_000);
});
