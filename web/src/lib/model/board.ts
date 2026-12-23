import type { Category, Project, Task } from '#lib/core/types.ts';
import { display, preview, refs } from './description';
import { categoryVisible, lineMatches, sectionVisible, taskVisible, type Filter } from './filter';
import { find, finished, isLine, isLoose, isSeparator } from './project';

export type Row = {
	task: Task;
	depth: number;
	under: number;
	childDone: number;
	childTotal: number;
	images: number;
	preview: string;
	/** Shown only by a peek, or held where an edit left it though the filter no longer matches. */
	muted: boolean;
	folded: boolean;
	/** Per ancestor, from the top level down: its line passes this row, ends at it, or is already done. */
	guides: Guide[];
	/** The rows under it are drawn right below it. */
	open: boolean;
};

export type Guide = 'through' | 'end' | '';

/** Pixels a level steps right, as the phone's 24dp. */
export const indent = 24;

/** A folded header also tells what the TUI's does of the rows it hides. A loose group's is the gap before its run. */
export type Header = {
	kind: 'header';
	key: string;
	cat: string;
	category: Category;
	folded: boolean;
	status: string;
	done: number;
	total: number;
};

export type RowLine = { kind: 'row'; key: string; cat: string; row: Row };
export type Hidden = { kind: 'hidden'; key: string; cat: string; count: number; peeking: boolean };
/** A separator the filter hides, in its place: the count of its run's rows, which a peek at its ID reveals. */
export type Section = { kind: 'section'; key: string; cat: string; row: Row; count: number; revealed: boolean };
export type NoTasks = { kind: 'empty'; key: string; cat: string };
export type Line = Header | RowLine | Hidden | Section | NoTasks;

export function blockEnd(tasks: Task[], i: number): number {
	const inside = new Set([tasks[i].id]);
	let end = i + 1;
	while (end < tasks.length && inside.has(tasks[end].parent_id ?? '')) inside.add(tasks[end++].id);
	return end;
}

export function depths(tasks: Task[]): number[] {
	const at = new Map<string, number>();
	return tasks.map((t) => {
		const depth = t.parent_id && at.has(t.parent_id) ? at.get(t.parent_id)! + 1 : 0;
		at.set(t.id, depth);
		return depth;
	});
}

export function shownRows(cat: Category, filter: Filter, held: Set<string> = new Set()): boolean[] {
	const tasks = cat.tasks;
	let section = '';
	const shown = tasks.map((t) => {
		if (isSeparator(t)) section = t.id;
		if (held.has(t.id)) return true;
		if (!sectionVisible(filter, section)) return false;
		return isLine(t) ? lineMatches(filter, t, cat) : taskVisible(filter, t, cat);
	});
	const at = new Map(tasks.map((t, i) => [t.id, i]));
	for (let i = tasks.length - 1; i >= 0; i--) {
		const parent = shown[i] ? at.get(tasks[i].parent_id ?? '') : undefined;
		if (parent !== undefined) shown[parent] = true;
	}
	// A separator shows with a row of its section, up to the next separator or the category's end.
	for (let start = 0; start < tasks.length; ) {
		let end = start + 1;
		while (end < tasks.length && !isSeparator(tasks[end])) end++;
		if (isSeparator(tasks[start])) for (let j = start + 1; j < end; j++) shown[start] ||= shown[j];
		start = end;
	}
	return shown;
}

/** operations.HiddenSectionEnd: the run a hidden separator opens ends at the next shown row or separator. */
export function hiddenSectionEnd(tasks: Task[], shown: boolean[], sep: number): number {
	let end = sep + 1;
	while (end < tasks.length && !shown[end] && !isSeparator(tasks[end])) end++;
	return end;
}

/** Whether a separator or a note added first in cat would show under the filter: a separator always draws in a shown category. */
export function addedLineShows(cat: Category, filter: Filter, kind: 'note' | 'separator', after = ''): boolean {
	if (kind === 'separator') return categoryVisible(filter, cat);
	const added = { id: '+', title: '', status: 'todo', kind, created_at: '', updated_at: '' } as Task;
	const at = cat.tasks.findIndex((t) => t.id === after) + 1;
	return shownRows({ ...cat, tasks: cat.tasks.toSpliced(at, 0, added) }, filter)[at];
}

/** Where a category's menu adds a line: after `last`, the line it added before, while only lines sit above it; else first. */
export function lineAfter(cat: Category, last: string): string {
	const at = cat.tasks.findIndex((t) => t.id === last);
	return at >= 0 && cat.tasks.slice(0, at + 1).every(isLine) ? last : '';
}

function row(task: Task, cat: Category, filter: Filter, held: Set<string>, hidden: boolean): Row {
	return {
		task,
		depth: 0,
		under: 0,
		childDone: 0,
		childTotal: 0,
		images: refs(task.description).length,
		preview: preview(task.description),
		muted: !isLine(task) && (hidden || (held.has(task.id) && !taskVisible(filter, task, cat))),
		folded: false,
		guides: [],
		open: false
	};
}

function aggregateStatus(tasks: Task[]): string {
	if (tasks.length === 0) return '';
	if (tasks.some((t) => t.status === 'in_progress')) return 'in_progress';
	if (tasks.every(finished)) return 'completed';
	if (tasks.some(finished)) return 'in_progress';
	return 'todo';
}

function header(cat: Category): Header {
	return { kind: 'header', key: 'c:' + cat.id, cat: cat.id, category: cat, folded: false, status: '', done: 0, total: 0 };
}

function foldedHeader(cat: Category): Header {
	const tasks = cat.tasks.filter((t) => !isLine(t));
	return { ...header(cat), folded: true, status: aggregateStatus(tasks), done: tasks.filter(finished).length, total: tasks.length };
}

/**
 * The list the TUI draws: every category header, rows in file order with the finished ones in
 * place, a separator the filter hides as its section's line, and a line counting the other rows
 * the filter hides. A folded category shows its header alone; a folded row hides every row under it.
 */
export function lines(
	project: Project,
	filter: Filter,
	{ peek, held = new Set(), folds = new Set() }: { peek?: string; held?: Set<string>; folds?: Set<string> } = {}
): Line[] {
	const out: Line[] = [];
	for (const cat of project.categories) {
		if (folds.has(cat.id) && !isLoose(cat)) {
			out.push(foldedHeader(cat));
			continue;
		}
		out.push(header(cat));
		const first = out.length;
		const shown = shownRows(cat, filter, held);
		const peeking = peek === cat.id;
		const tasks = cat.tasks;
		const depth = depths(tasks);
		const sections = categoryVisible(filter, cat);
		const run: (string | undefined)[] = [];
		const visible = (j: number) => shown[j] || (run[j] === undefined ? peeking : run[j] === peek);
		const draw = (j: number): Row => {
			const under = tasks.slice(j + 1, blockEnd(tasks, j));
			const kids = under.filter((t) => !isLine(t));
			return {
				...row(tasks[j], cat, filter, held, !shown[j]),
				depth: depth[j],
				under: under.length,
				childDone: kids.filter(finished).length,
				childTotal: kids.length,
				folded: under.length > 0 && folds.has(tasks[j].id)
			};
		};
		for (let i = 0; i < tasks.length; ) {
			const end = blockEnd(tasks, i);
			if (sections && isSeparator(tasks[i]) && !shown[i] && hiddenSectionEnd(tasks, shown, i) > i + 1) {
				const runEnd = hiddenSectionEnd(tasks, shown, i);
				for (let j = i + 1; j < runEnd; j++) run[j] = tasks[i].id;
				out.push({
					kind: 'section',
					key: 't:' + tasks[i].id,
					cat: cat.id,
					row: row(tasks[i], cat, filter, held, true),
					count: runEnd - i - 1,
					revealed: peek === tasks[i].id
				});
			} else if (visible(i) || (sections && isSeparator(tasks[i]))) {
				for (let j = i; j < end; ) {
					if (j > i && !visible(j)) {
						j++;
						continue;
					}
					const r = draw(j);
					out.push({ kind: 'row', key: 't:' + tasks[j].id, cat: cat.id, row: r });
					j += r.folded ? r.under + 1 : 1;
				}
			}
			i = end;
		}
		const hidden = tasks.filter((t, i) => !shown[i] && !isLine(t) && run[i] === undefined).length;
		if (hidden > 0) out.push({ kind: 'hidden', key: 'h:' + cat.id, cat: cat.id, count: hidden, peeking });
		if (out.length === first && !isLoose(cat)) out.push({ kind: 'empty', key: 'n:' + cat.id, cat: cat.id });
	}
	return thread(out);
}

/** Sets each row's guides and whether it is open from the rows drawn after it, as the list shows them. */
function thread(out: Line[]): Line[] {
	let later: boolean[] = [];
	let next: Row | undefined;
	for (let i = out.length - 1; i >= 0; i--) {
		const line = out[i];
		if (line.kind !== 'row') {
			later = [];
			next = undefined;
			continue;
		}
		const r = line.row;
		const d = r.depth;
		r.guides = Array.from({ length: d }, (_, k) => (later[k + 1] ? 'through' : k + 1 === d ? 'end' : ''));
		r.open = !!next && next.depth > d;
		later.length = d;
		later[d] = true;
		next = r;
	}
	return out;
}

/** The TUI's smartcase: an uppercase letter in the query makes it case-sensitive. */
function contains(text: string, query: string): boolean {
	return query === query.toLowerCase() ? text.toLowerCase().includes(query) : text.includes(query);
}

function matches(task: Task, query: string): boolean {
	return contains(task.title, query) || contains(display(task.description), query);
}

/** The TUI's search as a narrower list: a row stays when it or a row under it matches, every row under a matching category. */
export function search(all: Line[], query: string): Line[] {
	const q = query.trim();
	if (q === '') return all;
	const keep = new Set<Line>();
	let named = false;
	let above: RowLine[] = [];
	for (const line of all) {
		if (line.kind === 'header') {
			named = !isLoose(line.category) && contains(line.category.name, q);
			if (named) keep.add(line);
			above = [];
		} else if (line.kind === 'row') {
			while (above.length && above.at(-1)!.row.depth >= line.row.depth) above.pop();
			if (named || matches(line.row.task, q)) for (const l of [...above, line]) keep.add(l);
			above.push(line);
		} else if (line.kind === 'empty' && named) keep.add(line);
	}
	const out: Line[] = [];
	let header: Header | undefined;
	for (const line of all) {
		if (line.kind === 'header') header = line;
		if (!keep.has(line)) continue;
		if (header && line !== header) out.push(header);
		header = undefined;
		out.push(line.kind === 'row' ? { ...line, row: { ...line.row } } : line);
	}
	return thread(out);
}

/** The category the bar names and an add goes to: the focus, unless the filter hides it. */
export function target(project: Project, filter: Filter, focus: string | undefined): Category | undefined {
	return (
		project.categories.find((c) => c.id === focus && categoryVisible(filter, c)) ??
		project.categories.find((c) => categoryVisible(filter, c)) ??
		project.categories[0]
	);
}

/**
 * The row a new top-level note lands above: the cursor's note when one is given, else the one in focus. A run of
 * top-level rows gives the note after it, or its own first row when none follows. "" in an empty project.
 */
export function noteBelow(project: Project, cursor: string, focus: string | undefined): string {
	const selected = cursor.startsWith('c:') ? cursor.slice(2) : cursor.startsWith('t:') ? find(project, cursor.slice(2))?.cat.id : undefined;
	const group = project.categories.find((c) => c.id === selected) ?? project.categories.find((c) => c.id === focus) ?? project.categories[0];
	if (!group) return '';
	return isLoose(group) ? group.next || (group.tasks[0]?.id ?? '') : group.id;
}

/** The rows a cursor walks, in the order the list draws them: headers, then each row. */
export function stops(shown: Line[]): string[] {
	return shown.filter((l) => l.kind !== 'empty' && !(l.kind === 'header' && isLoose(l.category))).map((l) => l.key);
}

/** The IDs of the project's rows the list doesn't draw, which a J or K steps over as the TUI's. */
export function unshown(project: Project, shown: Line[]): string[] {
	const drawn = new Set(shown.flatMap((l) => (l.kind === 'row' ? [l.row.task.id] : [])));
	return project.categories.flatMap((c) => c.tasks.filter((t) => !drawn.has(t.id)).map((t) => t.id));
}

export function rowAt(shown: Line[], key: string): Row | undefined {
	const line = shown.find((l) => l.key === key);
	return line?.kind === 'row' ? line.row : undefined;
}
