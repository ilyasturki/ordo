import { describe, expect, it } from 'vitest';
import type { Category, Project, Status, Task } from '#lib/core/types.ts';
import { addedLineShows, lineAfter, lines, noteBelow, rowAt, search, shownRows, stops, target, unshown, type Header, type Line } from './board';
import { fields, join, preview, refs } from './description';
import { active, categoryVisible, fromFile, hasValues, noFilter, pruned, toFile, type Filter } from './filter';
import { deletedWith, hasVersion, moveTargets, nextTag, projectDeletedWith, priorityLabel, priorities, rankProjects, reversedCategories, separatorAbove, since, workspaceOf, workspaces } from './project';

function task(id: string, o: { status?: Status; parent?: string; priority?: string; tag?: string; kind?: Task['kind']; title?: string; description?: string } = {}): Task {
	return {
		id,
		parent_id: o.parent,
		title: o.title ?? id,
		status: o.status ?? 'todo',
		priority: o.priority,
		tag_color: o.tag,
		kind: o.kind,
		description: o.description,
		created_at: '',
		updated_at: ''
	};
}

function cat(id: string, name: string, tasks: Task[] = []): Category {
	return { id, name, created_at: '', tasks };
}

function project(categories: Category[]): Project {
	return { id: 'p', name: 'P', created_at: '', updated_at: '', categories };
}

const f = (o: Partial<Filter>): Filter => ({ ...noFilter, ...o });

// Deep [n note (t1 done (t2 (t3 high)), m note (k done blue)), s done, —sep, z].
const deep = project([
	cat('deep', 'Deep', [
		task('n', { kind: 'note' }),
		task('t1', { parent: 'n', status: 'completed' }),
		task('t2', { parent: 't1' }),
		task('t3', { parent: 't2', priority: 'high' }),
		task('m', { parent: 'n', kind: 'note' }),
		task('k', { parent: 'm', status: 'completed', tag: 'blue' }),
		task('s', { status: 'completed' }),
		task('sep', { kind: 'separator' }),
		task('z')
	])
]);

const board = project([
	cat('feat', 'Feature', [
		task('a', { status: 'in_progress' }),
		task('a1', { status: 'completed', parent: 'a' }),
		task('a2', { parent: 'a', priority: 'high' }),
		task('sep', { kind: 'separator' }),
		task('b', { status: 'completed' }),
		task('c', { tag: 'green-diamond' })
	]),
	cat('ui', 'UI', [task('d', { status: 'cancelled' })]),
	cat('fix', 'Fix', [task('e', { priority: 'high' })])
]);

/** A top-level row and the rows drawn under it read as one entry, "a,  a1,  a2". */
function shape(ls: Line[]): string[] {
	const out: string[] = [];
	for (const l of ls) {
		switch (l.kind) {
			case 'header':
				out.push(`# ${l.category.name}`);
				break;
			case 'row': {
				const id = l.row.task.id + (l.row.muted ? '~' : '');
				if (l.row.depth > 0) out[out.length - 1] += ',  ' + id;
				else out.push(id);
				break;
			}
			case 'hidden':
				out.push(`(${l.count} hidden${l.peeking ? ', peeking' : ''})`);
				break;
			case 'section':
				out.push(`[${l.row.task.title} · ${l.count}${l.revealed ? ', revealed' : ''}]`);
				break;
			case 'empty':
				out.push('(no tasks)');
		}
	}
	return out;
}

const rows = (ls: Line[]) => ls.flatMap((l) => (l.kind === 'row' ? [l.row] : []));

describe('board', () => {
	it('targets the focus unless the filter hides it', () => {
		expect(target(board, noFilter, 'fix')?.id).toBe('fix');
		expect(target(board, noFilter, undefined)?.id).toBe('feat');
		expect(target(board, noFilter, 'gone')?.id).toBe('feat');
		expect(target(board, f({ categories: ['fix'] }), 'feat')?.id).toBe('fix');
		expect(target(board, f({ categories: ['feat'] }), 'ui')?.id).toBe('feat');
		expect(target(project([]), noFilter, undefined)).toBeUndefined();
	});

	it('says so for an empty category', () => {
		const empty = project([cat('a', 'A'), cat('c', 'C', [task('s', { kind: 'separator' })])]);
		expect(shape(lines(empty, noFilter))).toEqual(['# A', '(no tasks)', '# C', 's']);
		expect(shape(lines(empty, f({ statuses: ['todo'] })))).toEqual(['# A', '(no tasks)', '# C', 's']);
	});

	it('counts the rows a filter hides', () => {
		expect(shape(lines(board, f({ tags: ['blue'] })))).toEqual(['# Feature', '[sep · 2]', '(3 hidden)', '# UI', '(1 hidden)', '# Fix', '(1 hidden)']);
	});

	it('keeps finished rows in place with no filter', () => {
		expect(shape(lines(board, noFilter))).toEqual(['# Feature', 'a,  a1,  a2', 'sep', 'b', 'c', '# UI', 'd', '# Fix', 'e']);
	});

	it('shows a parent when a child matches, and a separator it hides as its section’s line', () => {
		expect(shape(lines(board, f({ priorities: ['high'] })))).toEqual(['# Feature', 'a,  a2', '[sep · 2]', '(1 hidden)', '# UI', '(1 hidden)', '# Fix', 'e']);
	});

	// Trip [x done, p, —Done, b done, k done, —Next, c, r, q done], Two [—, d done, —End].
	const trip = (o: { tag?: string } = {}) =>
		project([
			cat('trip', 'Trip', [
				task('x', { status: 'completed' }),
				task('p', { tag: o.tag }),
				task('done', { kind: 'separator', title: 'Done', tag: o.tag }),
				task('b', { status: 'completed' }),
				task('k', { status: 'completed' }),
				task('next', { kind: 'separator', title: 'Next' }),
				task('c'),
				task('r'),
				task('q', { status: 'completed' })
			]),
			cat('two', 'Two', [task('u', { kind: 'separator', title: '' }), task('d', { status: 'completed' }), task('end', { kind: 'separator', title: 'End' })])
		]);

	it('draws a separator the filter hides as its section’s line, counting its run apart', () => {
		const todo = f({ statuses: ['todo'] });
		expect(shape(lines(trip(), todo))).toEqual(['# Trip', 'p', '[Done · 2]', 'next', 'c', 'r', '(2 hidden)', '# Two', '[ · 1]', 'end']);
		expect(stops(lines(trip(), todo))).toEqual(['c:trip', 't:p', 't:done', 't:next', 't:c', 't:r', 'h:trip', 'c:two', 't:u', 't:end']);
		expect(shape(lines(trip(), todo, { peek: 'done' })).slice(0, 9), 'a revealed run, muted under its line').toEqual(['# Trip', 'p', '[Done · 2, revealed]', 'b~', 'k~', 'next', 'c', 'r', '(2 hidden)']);
		expect(shape(lines(trip(), todo, { peek: 'trip' })).slice(0, 9), 'the category’s peek leaves the run behind its line').toEqual(['# Trip', 'x~', 'p', '[Done · 2]', 'next', 'c', 'r', 'q~', '(2 hidden, peeking)']);
		expect(shape(lines(trip(), todo, { held: new Set(['done']) })).slice(0, 7), 'a held separator').toEqual(['# Trip', 'p', 'done', 'next', 'c', 'r', '(4 hidden)']);
		expect(shape(lines(trip(), todo, { held: new Set(['d']) })).slice(-4), 'a held row').toEqual(['# Two', 'u', 'd~', 'end']);
		expect(shape(lines(trip({ tag: 'green' }), f({ tags: ['green'] }))).slice(0, 5), 'its own tag').toEqual(['# Trip', 'p', 'done', '[Next · 3]', '(3 hidden)']);
		expect(shape(lines(trip(), f({ categories: ['two'] }))).slice(0, 2), 'not in a category the filter leaves out').toEqual(['# Trip', '(7 hidden)']);
		expect(shape(lines(trip(), noFilter)).slice(0, 10)).toEqual(['# Trip', 'x', 'p', 'done', 'b', 'k', 'next', 'c', 'r', 'q']);
		expect(shape(search(lines(trip(), todo), 'e')), 'search leaves the lines out').toEqual(['# Trip', 'next', '# Two', 'end']);
	});

	it('names the rows the list doesn’t draw', () => {
		const todo = f({ statuses: ['todo'] });
		expect(unshown(trip(), lines(trip(), todo))).toEqual(['x', 'done', 'b', 'k', 'q', 'u', 'd']);
		expect(unshown(trip(), lines(trip(), todo, { peek: 'done' }))).toEqual(['x', 'done', 'q', 'u', 'd']);
		expect(unshown(board, lines(board, noFilter, { folds: new Set(['a', 'fix']) }))).toEqual(['a1', 'a2', 'e']);
		expect(unshown(board, lines(board, noFilter))).toEqual([]);
	});

	it('keeps a note under a status or priority filter, and a separator with its section', () => {
		const sections = (green: string[] = []) => {
			const line = (id: string, kind: 'note' | 'separator') => task(id, { kind, tag: green.includes(id) ? 'green' : undefined });
			return project([
				cat('c1', 'A', [task('t1'), line('s1', 'separator'), line('n1', 'note'), task('t2', { status: 'completed', tag: 'blue' }), line('s2', 'separator'), task('t3'), line('n2', 'note'), line('s4', 'separator')]),
				cat('c2', 'B', [line('s3', 'separator'), task('t4')])
			]);
		};
		const shown = (p: Project, filter: Filter) => p.categories.flatMap((c) => c.tasks.filter((_, i) => shownRows(c, filter)[i]).map((t) => t.id));
		expect(shown(sections(), f({ statuses: ['todo'] }))).toEqual(['t1', 's1', 'n1', 's2', 't3', 'n2', 's3', 't4']);
		expect(shown(sections(), f({ statuses: ['completed'] }))).toEqual(['s1', 'n1', 't2', 's2', 'n2']);
		expect(shown(sections(), f({ priorities: ['high'] }))).toEqual(['s1', 'n1', 's2', 'n2']);
		expect(shown(sections(['n2', 's4']), f({ tags: ['green'] }))).toEqual(['s2', 'n2', 's4']);
		expect(shown(sections(['s4']), f({ statuses: ['todo'], tags: ['green'] }))).toEqual(['s4']);
		expect(shown(sections(), f({ categories: ['c1'] }))).toEqual(['t1', 's1', 'n1', 't2', 's2', 't3', 'n2', 's4']);
		expect(shown(sections(['s3']), f({ categories: ['c1'], tags: ['green'] }))).toEqual([]);
		expect(shown(sections(), f({ statuses: ['todo'], off: true }))).toHaveLength(10);

		const p = sections();
		const todo = f({ statuses: ['todo'] });
		expect(addedLineShows(p.categories[0], todo, 'note')).toBe(true);
		expect(addedLineShows(p.categories[1], todo, 'separator'), 'a separator always draws').toBe(true);
		expect(addedLineShows(p.categories[1], f({ categories: ['c1'] }), 'separator'), 'not in a category left out').toBe(false);
		expect(addedLineShows(p.categories[1], noFilter, 'separator')).toBe(true);
	});

	it("adds a menu's next line after the last one while only lines sit above it", () => {
		const c = cat('c', 'C', [task('s1', { kind: 'separator' }), task('n1', { kind: 'note', title: 'N' }), task('t'), task('s2', { kind: 'separator' })]);
		expect(lineAfter(c, 'n1')).toBe('n1');
		expect(lineAfter(c, 's1')).toBe('s1');
		expect(lineAfter(c, 's2'), 'a task above it: first again').toBe('');
		expect(lineAfter(c, 'gone')).toBe('');
		expect(lineAfter(c, '')).toBe('');
	});

	it('draws two separators in a row under a filter, the first as a real separator', () => {
		const two = project([cat('c', 'C', [task('s1', { kind: 'separator', title: 'One' }), task('s2', { kind: 'separator', title: 'Two' }), task('t'), task('x', { status: 'completed' })])]);
		expect(shape(lines(two, f({ statuses: ['todo'] })))).toEqual(['# C', 's1', 's2', 't', '(1 hidden)']);
		expect(shape(lines(two, f({ statuses: ['completed'] })))).toEqual(['# C', 's1', 's2', 'x', '(1 hidden)']);
		expect(shape(lines(two, f({ statuses: ['cancelled'] })))).toEqual(['# C', 's1', '[Two · 2]']);
	});

	it('keeps only the rows of the listed sections, every separator drawn', () => {
		const p = trip();
		const done = f({ sections: ['done'] });
		expect(shape(lines(p, done))).toEqual(['# Trip', 'done', 'b', 'k', '[Next · 3]', '(2 hidden)', '# Two', '[ · 1]', 'end']);
		expect(shape(lines(p, f({ sections: ['done', 'end'], statuses: ['todo'] }))), 'with the other lists').toEqual(['# Trip', '[Done · 2]', '[Next · 3]', '(2 hidden)', '# Two', '[ · 1]', 'end']);
		expect(shape(lines(p, { ...done, off: true })).slice(0, 4), 'off shows every row').toEqual(['# Trip', 'x', 'p', 'done']);
		expect(toFile(fromFile({ sections: ['b2', 'a1'] }))).toEqual({ sections: ['a1', 'b2'] });
		expect(pruned(f({ sections: ['done', 'gone'] }), p).sections, 'a separator the project lost').toEqual(['done']);
	});

	it('hides the categories a filter leaves out', () => {
		const sel = f({ categories: ['feat'] });
		expect(categoryVisible(sel, board.categories[0])).toBe(true);
		expect(categoryVisible(sel, board.categories[1])).toBe(false);
		expect(shape(lines(board, sel))).toEqual(['# Feature', 'a,  a1,  a2', 'sep', 'b', 'c', '# UI', '(1 hidden)', '# Fix', '(1 hidden)']);
	});

	it('draws every row under a top-level row, each at its depth', () => {
		const all = rows(lines(deep, noFilter));
		expect(all.map((r) => [r.task.id, r.depth])).toEqual([['n', 0], ['t1', 1], ['t2', 2], ['t3', 3], ['m', 1], ['k', 2], ['s', 0], ['sep', 0], ['z', 0]]);
		expect(all[0], 'a note counts the tasks under it, at every depth').toMatchObject({ under: 5, childDone: 2, childTotal: 4 });
		expect(all[1]).toMatchObject({ under: 2, childDone: 0, childTotal: 2 });
		expect(all[3]).toMatchObject({ under: 0, childTotal: 0 });
		expect(all[6]).toMatchObject({ depth: 0, under: 0 });
		expect(stops(lines(deep, noFilter))).toEqual(['c:deep', 't:n', 't:t1', 't:t2', 't:t3', 't:m', 't:k', 't:s', 't:sep', 't:z']);
		expect(rowAt(lines(deep, noFilter), 't:t3')).toMatchObject({ depth: 3 });
		expect(rowAt(lines(deep, noFilter), 'c:deep')).toBeUndefined();
	});

	it('runs each open row’s line down to its last child drawn', () => {
		const guides = (ls: Line[]) => rows(ls).map((r) => `${r.task.id}${r.open ? '+' : ''} ${r.guides.map((g) => ({ through: '|', end: 'L', '': ' ' })[g]).join('')}`.trimEnd());
		expect(guides(lines(deep, noFilter))).toEqual(['n+', 't1+ |', 't2+ |L', 't3 | L', 'm+ L', 'k  L', 's', 'sep', 'z']);
		expect(guides(lines(deep, noFilter, { folds: new Set(['t1']) })).slice(0, 4), 'a folded row is closed').toEqual(['n+', 't1 |', 'm+ L', 'k  L']);
		expect(guides(lines(deep, f({ statuses: ['completed'] }))).slice(0, 4), 'the last child is the last one shown').toEqual(['n+', 't1 |', 'm+ L', 'k  L']);
		expect(guides(search(lines(deep, noFilter), 't2')), 'and the last one searched').toEqual(['n+', 't1+ L', 't2  L']);
	});

	it('judges the tasks under a note and keeps it and its notes, with every row a shown one sits under', () => {
		const shown = (filter: Partial<Filter>, held: string[] = []) => shape(lines(deep, f(filter), { held: new Set(held) }));
		expect(shown({ statuses: ['todo'] }), 'a finished parent of an open task').toEqual(['# Deep', 'n,  t1,  t2,  t3,  m', 'sep', 'z', '(2 hidden)']);
		expect(shown({ statuses: ['completed'] })).toEqual(['# Deep', 'n,  t1,  m,  k', 's', '[sep · 1]', '(2 hidden)']);
		expect(shown({ priorities: ['high'] }), 'three levels of rows above a match').toEqual(['# Deep', 'n,  t1,  t2,  t3,  m', '[sep · 1]', '(2 hidden)']);
		expect(shown({ tags: ['green'] }), 'a tag hides a note').toEqual(['# Deep', '[sep · 1]', '(5 hidden)']);
		expect(shown({ tags: ['blue'] }), 'unless a row under it wears it').toEqual(['# Deep', 'n,  m,  k', '[sep · 1]', '(4 hidden)']);
		expect(shown({ categories: ['other'] })).toEqual(['# Deep', '(6 hidden)']);
		expect(shown({ statuses: ['todo'] }, ['k']), 'a held row').toEqual(['# Deep', 'n,  t1,  t2,  t3,  m,  k~', 'sep', 'z', '(1 hidden)']);
		expect(shape(search(lines(deep, noFilter), 't3')), 'a search keeps the rows above a match').toEqual(['# Deep', 'n,  t1,  t2,  t3']);
		expect(shape(search(lines(deep, noFilter), 'z')), 'and hides a note that doesn’t match').toEqual(['# Deep', 'z']);
	});

	it('reads medium and untagged as the empty buckets, and a diamond as its dot', () => {
		const ids = rows(lines(board, f({ priorities: [''], tags: [''] }))).map((r) => r.task.id);
		expect(ids).toEqual(['a', 'a1', 'sep', 'b', 'd']);
		expect(rows(lines(board, f({ tags: ['green'] }))).map((r) => r.task.id)).toEqual(['sep', 'c']);
	});

	it('mutes a peek and a held row', () => {
		const todo = f({ statuses: ['todo'] });
		expect(shape(lines(board, todo, { peek: 'feat' }))).toEqual(['# Feature', 'a,  a1~,  a2', 'sep', 'b~', 'c', '(2 hidden, peeking)', '# UI', '(1 hidden)', '# Fix', 'e']);
		expect(shape(lines(board, todo, { held: new Set(['b']) })).slice(0, 6)).toEqual(['# Feature', 'a,  a2', 'sep', 'b~', 'c', '(1 hidden)']);
	});

	it('folds categories and rows', () => {
		expect(shape(lines(board, noFilter, { folds: new Set(['fix']) }))).toEqual(['# Feature', 'a,  a1,  a2', 'sep', 'b', 'c', '# UI', 'd', '# Fix']);
		const folded = lines(board, noFilter, { folds: new Set(['feat']) });
		expect(shape(folded)).toEqual(['# Feature', '# UI', 'd', '# Fix', 'e']);
		expect(folded[0]).toMatchObject({ folded: true, status: 'in_progress', done: 2, total: 5 });
		const ui = lines(board, noFilter, { folds: new Set(['ui']) }).find((l) => l.kind === 'header' && l.cat === 'ui') as Header;
		expect(ui).toMatchObject({ folded: true, status: 'completed', done: 1, total: 1 });
		const a = rows(lines(board, noFilter, { folds: new Set(['a']) }));
		expect(a[1].task.id).toBe('sep');
		expect(a[0]).toMatchObject({ folded: true, open: false, childDone: 1, childTotal: 2 });
		expect(rowAt(lines(board, noFilter, { folds: new Set(['b']) }), 't:b')!.folded).toBe(false);
		expect(shape(lines(board, f({ statuses: ['todo'] }), { folds: new Set(['feat', 'fix']) }))).toEqual(['# Feature', '# UI', '(1 hidden)', '# Fix']);
		expect(shape(lines(board, noFilter, { folds: new Set(['gone']) }))).toEqual(shape(lines(board, noFilter)));
	});

	it('folds a row at any depth with every row under it', () => {
		const folded = (...ids: string[]) => lines(deep, noFilter, { folds: new Set(ids) });
		expect(shape(folded('t1')).slice(0, 2)).toEqual(['# Deep', 'n,  t1,  m,  k']);
		expect(rowAt(folded('t1'), 't:t1')).toMatchObject({ folded: true, under: 2, childTotal: 2 });
		expect(unshown(deep, folded('t1'))).toEqual(['t2', 't3']);
		expect(shape(folded('t1', 'm')).slice(0, 2)).toEqual(['# Deep', 'n,  t1,  m']);
		expect(shape(folded('n', 't2')).slice(0, 2), 'a note folds too').toEqual(['# Deep', 'n']);
		expect(rowAt(folded('t3'), 't:t3')!.folded, 'not a row holding none').toBe(false);
		expect(shape(lines(deep, f({ statuses: ['todo'] }), { folds: new Set(['t2']) })).slice(0, 2)).toEqual(['# Deep', 'n,  t1,  t2,  m']);
	});

	it('turns a filter off without losing it', () => {
		const off = f({ priorities: ['high'], categories: ['fix'], off: true });
		expect(active(off)).toBe(false);
		expect(hasValues(off)).toBe(true);
		expect(shape(lines(board, off))).toEqual(shape(lines(board, noFilter)));
		expect(pruned(f({ categories: ['feat', 'gone'] }), board).categories).toEqual(['feat']);
	});

	it('writes and reads the view file shape', () => {
		expect(toFile(f({ priorities: ['', 'high'], tags: [''] }))).toEqual({ priorities: ['high', 'none'], tags: ['none'] });
		expect(toFile(f({ statuses: ['todo'], off: true }))).toEqual({ off: true, statuses: ['todo'] });
		expect(toFile(f({ off: true }))).toEqual({});
		expect(fromFile({ priorities: ['medium', 'none', 'high'], tags: ['none'] })).toEqual(f({ priorities: ['', 'high'], tags: [''] }));
	});
});

describe('search', () => {
	const searched = project([
		cat('feat', 'Feature', [
			task('a', { title: 'Parent' }),
			task('a1', { title: 'Pair a phone', parent: 'a' }),
			task('a2', { title: 'Other child', parent: 'a' }),
			task('sep', { title: 'Later', kind: 'separator' }),
			task('b', { title: 'Done', description: 'Reach ordo\n![holiday](attachments/00000000000000000000000000000000.png)' })
		]),
		cat('docs', 'Docs', [task('c', { title: 'Guide' }), task('d', { title: 'Notes' })]),
		cat('idle', 'Idle')
	]);
	const found = (q: string, filter = noFilter) => shape(search(lines(searched, filter), q));

	it('keeps matching rows under their category, smartcase', () => {
		expect(found('pair')).toEqual(['# Feature', 'a,  a1']);
		expect(found('Pair')).toEqual(['# Feature', 'a,  a1']);
		expect(found('PAIR')).toEqual([]);
		expect(found('later')).toEqual(['# Feature', 'sep']);
		expect(found('reach')).toEqual(['# Feature', 'b']);
		expect(found('docs')).toEqual(['# Docs', 'c', 'd']);
		expect(found('idle')).toEqual(['# Idle', '(no tasks)']);
		expect(found('▣ holiday')).toEqual(['# Feature', 'b']);
		expect(found('attachments/')).toEqual([]);
		expect(found('pair', f({ statuses: ['completed'] }))).toEqual([]);
	});

	it('looks through folds', () => {
		expect(shape(search(lines(board, noFilter), 'a1'))).toEqual(['# Feature', 'a,  a1']);
	});
});

describe('description', () => {
	const img = '![shot](attachments/0123456789abcdef0123456789abcdef.png)';

	it('splits details from the image lines under them', () => {
		expect(fields(`Some text\n${img}\n`)).toEqual({ text: 'Some text', images: [img] });
		expect(fields(`Some text\n\n${img}`).images).toEqual([]);
		expect(fields(`${img}\nafter`)).toEqual({ text: `${img}\nafter`, images: [] });
		expect(join('Some text', [img])).toBe(`Some text\n${img}`);
		expect(join('  ', [img])).toBe(img);
	});

	it('previews text without images and reads refs', () => {
		expect(preview(`  one   two \n\n${img}\nthree\nfour`)).toBe('one two\nthree');
		expect(refs(`${img}\n${img}\n![x](https://e.com/a.png)`)).toEqual([
			{ name: 'shot', target: 'attachments/0123456789abcdef0123456789abcdef.png', file: '0123456789abcdef0123456789abcdef.png' }
		]);
	});
});

describe('project', () => {
	it('reads versions and priorities as the phone does', () => {
		expect(hasVersion('v1.2')).toBe(true);
		expect(hasVersion('Release 1.2.3')).toBe(true);
		expect(hasVersion('1.2.3.4')).toBe(false);
		expect(hasVersion('Next')).toBe(false);
		expect(priorities.map(priorityLabel)).toEqual(['Critical', 'High', 'Medium', 'Low', 'Trivial']);
	});

	it('ranks pinned first, then the last change, then the name', () => {
		const p = (id: string, updated: string, pinned = false): Project => ({ id, name: id, pinned, created_at: '', updated_at: updated, categories: [] });
		const ranked = rankProjects([
			p('old', '2026-01-01T00:00:00Z'),
			p('pinned-old', '2026-01-02T00:00:00Z', true),
			p('new', '2026-03-01T00:00:00Z'),
			p('pinned-new', '2026-02-01T00:00:00Z', true),
			p('Beta', '2026-02-01T00:00:00Z'),
			p('alpha', '2026-02-01T00:00:00Z')
		]);
		expect(ranked.map((x) => x.id)).toEqual(['pinned-new', 'pinned-old', 'new', 'alpha', 'Beta', 'old']);
	});

	it('lists the workspaces by name, Other last, and keeps a chosen one while it holds projects', () => {
		const p = (id: string, group?: string): Project => ({ id, name: id, group, created_at: '', updated_at: '', categories: [] });
		const all = [p('a', 'Work'), p('o'), p('b', 'perso'), p('c', ' work ')];
		expect(workspaces(all)).toEqual([
			{ key: 'perso', name: 'perso', count: 1 },
			{ key: 'work', name: 'Work', count: 2 },
			{ key: '', name: 'Other', count: 1 }
		]);
		expect(workspaceOf(all, 'work', 'b')).toBe('work');
		expect(workspaceOf(all, 'gone', 'b')).toBe('perso');
		expect(workspaceOf(all, undefined, 'o')).toBe('');
		expect(workspaceOf(all, undefined, 'nope')).toBe('perso');
		expect(workspaceOf([], undefined, '')).toBe('');
	});

	it('says how long ago a change was', () => {
		const now = Date.parse('2026-12-12T12:00:00Z');
		const ago = (ms: number) => since(new Date(now - ms).toISOString(), now);
		const min = 60_000;
		expect([ago(10_000), ago(5 * min), ago(120 * min), ago(30 * 60 * min), ago(3 * 24 * 60 * min)]).toEqual(['now', '5 min', '2 h', 'Yesterday', '3 d']);
		expect([ago(15 * 24 * 60 * min), ago(75 * 24 * 60 * min), ago(800 * 24 * 60 * min), since('', now)]).toEqual(['2 w', '2 mo', '2 y', '']);
	});
});

describe('deleted with', () => {
	it('counts with a real plural and leaves out what is not there', () => {
		const note = task('n', { kind: 'note' });
		expect(deletedWith(cat('a', 'A'))).toBe('');
		expect(deletedWith(cat('a', 'A', [task('t'), note]))).toBe('Its 1 task goes too.');
		expect(deletedWith(cat('a', 'A', [task('t'), task('u')]))).toBe('Its 2 tasks go too.');
		expect(projectDeletedWith(project([]))).toBe('');
		expect(projectDeletedWith(project([cat('a', 'A')]))).toBe('Its 1 top-level note goes too.');
		expect(projectDeletedWith(project([cat('a', 'A'), cat('b', 'B')]))).toBe('Its 2 top-level notes go too.');
		expect(projectDeletedWith(project([cat('a', 'A', [task('t')])]))).toBe('Its 1 top-level note and 1 task go too.');
		expect(projectDeletedWith(project([cat('a', 'A', [task('t'), note]), cat('b', 'B', [task('u')])]))).toBe('Its 2 top-level notes and 2 tasks go too.');
	});
});

describe('nextTag', () => {
	const round = (others: Task[]) => {
		const row = task('r');
		const c = cat('c', 'C', [row, ...others]);
		const got: string[] = [];
		for (let i = 0; i <= 4; i++) {
			row.tag_color = nextTag(c, row);
			got.push(row.tag_color);
		}
		return got;
	};

	it('starts at the first dot no other open task wears, and reaches every dot', () => {
		expect(round([])).toEqual(['green', 'blue', 'magenta', 'cyan', '']);
		expect(round([task('a', { tag: 'green' }), task('b', { tag: 'blue-diamond' })])).toEqual(['magenta', 'cyan', 'green', 'blue', '']);
	});

	it('leaves out finished tasks and lines, and takes the least worn when all are', () => {
		expect(round([task('a', { tag: 'green', status: 'completed' }), task('n', { tag: 'green', kind: 'note' })])[0]).toBe('green');
		const worn = ['green', 'green', 'blue', 'magenta', 'cyan', 'cyan'].map((tag, i) => task('t' + i, { tag }));
		expect(round(worn)[0]).toBe('blue');
	});
});

describe('a group of loose top-level rows', () => {
	const loose: Category = { id: 'loose-x', name: 'Top level', created_at: '', tasks: [task('x'), task('y')], loose: true, last: 'y', next: 'docs' };
	const mixed = project([loose, cat('docs', 'Docs', [task('g')])]);

	it('keeps its mark out of the cursor stops and the search names', () => {
		const all = lines(mixed, noFilter);
		expect(stops(all)).toEqual(['t:x', 't:y', 'c:docs', 't:g']);
		expect(search(all, 'untitled')).toEqual([]);
		expect(search(all, 'y').map((l) => l.key)).toContain('t:y');
	});

	it('is never folded or shown empty', () => {
		const kept = lines(project([{ ...loose, tasks: [] }]), noFilter, { folds: new Set(['loose-x']) });
		expect(kept.every((l) => l.kind === 'header')).toBe(true);
	});
});

describe('the top level', () => {
	const loose = (row: Task, next?: string): Category => ({ id: 'loose-' + row.id, name: 'Top level', created_at: '', tasks: [row], loose: true, last: row.id, next });
	const call = loose(task('call'), 'docs');
	const mixed: Project = {
		...project([call, cat('docs', 'Docs', [task('g')]), loose(task('rule', { kind: 'separator' }), 'ui'), cat('ui', 'UI')]),
		tasks: [
			task('call'),
			task('docs', { kind: 'note', title: 'Docs' }),
			task('g', { parent: 'docs' }),
			task('rule', { kind: 'separator' }),
			task('ui', { kind: 'note', title: 'UI' })
		]
	};

	it('reverses every row of it', () => {
		expect(reversedCategories(mixed)).toEqual(['ui', 'rule', 'docs', 'call']);
	});

	it('is a place to move to, but not for a row already there', () => {
		expect(moveTargets(mixed, { cat: call, task: task('call') }).map((c) => c.name)).toEqual(['Docs', 'UI']);
		expect(moveTargets(mixed, { cat: mixed.categories[1], task: task('g') }).map((c) => c.name)).toEqual(['Top level', 'UI']);
		expect(moveTargets(mixed, { cat: call, task: task('under', { parent: 'call' }) }).map((c) => c.name)).toEqual(['Top level', 'Docs', 'UI']);
	});

	it('takes a new note above the note in sight', () => {
		expect(noteBelow(mixed, 't:g', 'ui'), 'the note of the selected row').toBe('docs');
		expect(noteBelow(mixed, '', 'ui'), 'the note the bar names').toBe('ui');
		expect(noteBelow(mixed, '', 'loose-call'), 'the note after a run of top-level rows').toBe('docs');
		expect(noteBelow(mixed, '', undefined), 'nothing measured yet').toBe('docs');
		expect(noteBelow({ ...mixed, categories: mixed.categories.slice(-1) }, '', undefined), 'a trailing run is never passed').toBe(mixed.categories.at(-1)!.loose ? mixed.categories.at(-1)!.tasks[0].id : mixed.categories.at(-1)!.id);
		expect(noteBelow({ ...mixed, categories: [] }, '', undefined), 'an empty project').toBe('');
	});

	it('takes a separator above a note, among the pinned ones too', () => {
		expect(separatorAbove(mixed, 'docs', 'Later', 'new')).toEqual([{ action: 'separator.add', new: 'new', ids: ['call'], title: 'Later' }]);
		expect(separatorAbove(mixed, 'call', '', 'new')).toEqual([{ action: 'separator.add', new: 'new', ids: [], title: '' }]);
		const pinned = { ...mixed, tasks: mixed.tasks!.map((t) => (t.id === 'docs' ? { ...t, pinned: true } : t)) };
		expect(separatorAbove(pinned, 'docs', '', 'new').map((op) => op.action)).toEqual(['separator.add', 'row.pin', 'task.place']);
	});
});
