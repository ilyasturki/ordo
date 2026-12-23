import type { Op } from '#lib/core/types.ts';
import { blockEnd, type Header, type Line, type RowLine, type Section } from './board';
import { isLooseId, isSeparator, under } from './project';

/** A line a drag lifts and drops around: a row, or a hidden section's line. */
export type Moving = RowLine | Section;

const moving = (line: Line | undefined): line is Moving => line?.kind === 'row' || line?.kind === 'section';
const level = (line: Line | undefined) => (line?.kind === 'row' ? line.row.depth : 0);

const loose = (line: Line) => line.kind === 'header' && !!line.category.loose;

/** A separator between top-level notes, which stands apart from what is above and below it. */
export const apart = (line: Line | undefined) =>
	!!line && isLooseId(line.cat) && (line.kind === 'section' || (line.kind === 'row' && line.row.depth === 0 && isSeparator(line.row.task)));

/**
 * The pixels to leave above each line, in the order shown: 40 between a note and a run of top-level rows, a separator's
 * own 16 below and a header's own 4 above counted in. A loose header takes none.
 */
export function spacing(order: Line[]): number[] {
	let header = false;
	let above: { line: Line; top: boolean } | undefined;
	return order.map((line) => {
		if (line.kind === 'header') header = !!line.category.loose;
		if (loose(line)) return 0;
		const top = line.kind !== 'header' && ((moving(line) && isTop(line)) || header);
		const prev = above;
		above = { line, top };
		if (!top) return prev?.top ? (apart(prev.line) ? 20 : 36) : 0;
		if (!prev) return apart(line) ? 4 : 16;
		if (!prev.top) return 40;
		return apart(line) ? 24 : 0;
	});
}

/** What a press on the line lifts: it and the rows drawn under it. */
export function carried(lines: Line[], key: string): Line[] {
	const i = lines.findIndex((l) => l.key === key);
	if (!moving(lines[i])) return [];
	let end = i + 1;
	while (lines[i].kind === 'row' && lines[end]?.kind === 'row' && level(lines[end]) > level(lines[i])) end++;
	return lines.slice(i, end);
}

/** A task or separator under no row and in no note: a drag keeps it at the top level. */
export const isTop = (line: Moving) => isLooseId(line.cat) && line.row.depth === 0;

/** A line that stands for a top-level row, the one a note's header heads included. */
function topLine(line: Line): line is Header | Moving {
	return line.kind === 'header' ? !line.category.loose : moving(line) && isTop(line);
}

const pinned = (line: Header | Moving) => !!(line.kind === 'header' ? line.category.pinned : line.row.task.pinned);

/** Every slot between two top-level rows, never inside a note, and never across the pinned run's end. */
function topSlot(others: Line[], slot: number, lifted: Moving): boolean {
	if (slot < 0 || slot > others.length) return false;
	const at = others[slot];
	if (at && !topLine(at) && !(at.kind === 'hidden' && isLooseId(at.cat))) return false;
	if (lifted.row.task.pinned) {
		const above = others.slice(0, slot).findLast(topLine);
		return !above || pinned(above);
	}
	const below = others.slice(slot).find(topLine);
	return !below || !pinned(below);
}

/**
 * The depths the lifted line can take at a slot, the index in the list without the lifted lines of
 * the line it lands above: from the row below's, so that one keeps its parent, to one under the row
 * above. A separator stays top-level, and nothing goes under a folded row.
 */
export function reach(others: Line[], slot: number, lifted: Moving): [number, number] | undefined {
	if (isTop(lifted)) return topSlot(others, slot, lifted) ? [0, 0] : undefined;
	if (slot < 1 || slot > others.length) return undefined;
	const above = others[slot - 1];
	if (above.kind !== 'header' && !moving(above)) return undefined;
	const nests = lifted.kind === 'row' && !isSeparator(lifted.row.task);
	const opens = above.kind === 'row' && !isSeparator(above.row.task) && !above.row.folded;
	const low = level(others[slot]);
	const high = nests ? level(above) + (opens ? 1 : 0) : 0;
	return low <= high ? [low, high] : undefined;
}

export function slotAllowed(others: Line[], slot: number, lifted: Moving): boolean {
	return reach(others, slot, lifted) !== undefined;
}

/** The depth a sideways move of dx pixels asks for, kept to what the slot allows. */
export function depthAt(others: Line[], slot: number, lifted: Moving, dx: number, indent: number): number {
	const [low, high] = reach(others, slot, lifted) ?? [0, 0];
	return Math.max(low, Math.min(high, level(lifted) + Math.round(dx / indent)));
}

/** The "No tasks" lines of categories a lifted line has entered, kept blank so the list holds still. */
export function entered(order: Line[]): Set<string> {
	const out = new Set<string>();
	let rows = false;
	for (const line of order) {
		if (line.kind === 'header') rows = false;
		else if (moving(line)) rows = true;
		else if (line.kind === 'empty' && rows) out.add(line.key);
	}
	return out;
}

/** The rows a filter keeps where a drag left them: those it lifted and those the lifted one sat under. */
export function holds(lines: Line[], lifted: Moving): string[] {
	if (lifted.kind !== 'row') return [];
	const out = carried(lines, lifted.key).flatMap((l) => (l.kind === 'row' ? [l.row.task.id] : []));
	let depth = lifted.row.depth;
	for (let i = lines.findIndex((l) => l.key === lifted.key) - 1; i >= 0 && depth > 0; i--) {
		const l = lines[i];
		if (l.kind === 'row' && l.row.depth < depth) {
			out.push(l.row.task.id);
			depth = l.row.depth;
		}
	}
	return out;
}

export type Drop = { id: string; cat: string; parent: string; before: string; unfold: boolean };

export function placeOp(drop: Drop): Op {
	return { action: 'task.place', ids: [drop.id], cat: under(drop.cat), ...(drop.parent && { parent: drop.parent }), before: drop.before };
}

function shape(order: Line[]): string[] {
	return order.filter((l) => l.kind === 'header' || moving(l)).map((l) => l.key);
}

/** The top-level row a top-level drag drops above, "" for the end. */
function topPlace(order: Line[], lifted: Moving, before: Line[]): Drop | undefined {
	const id = lifted.row.task.id;
	const from = before.findIndex((l) => l.key === lifted.key);
	const to = order.findIndex((l) => l.key === lifted.key);
	if (to === from || to < 0) return undefined;
	const headers = before.filter((l) => l.kind === 'header');
	const all = headers.flatMap((h) => (h.category.loose ? h.category.tasks.filter((t) => !t.parent_id).map((t) => t.id) : [h.cat]));
	const rest = all.filter((x) => x !== id);
	const rowId = (l: Header | Moving) => (l.kind === 'header' ? l.cat : l.row.task.id);
	// Rows the filter hides stay below a row moved down and above one moved up, as J and K leave them.
	let target: string;
	if (to < from) {
		const next = order.slice(to + 1).find(topLine);
		target = next ? rowId(next) : '';
	} else {
		const prev = order.slice(0, to).findLast(topLine)!;
		let last = rowId(prev);
		if (prev.kind === 'section' && !prev.revealed) {
			const tasks = headers.find((h) => h.cat === prev.cat)!.category.tasks;
			const at = tasks.findIndex((t) => t.id === last);
			last = tasks.slice(at, at + 1 + prev.count).findLast((t) => !t.parent_id)!.id;
		}
		target = rest[rest.indexOf(last) + 1] ?? '';
	}
	if (target === (all[all.indexOf(id) + 1] ?? '')) return undefined;
	return { id, cat: '', parent: '', before: target, unfold: false };
}

/**
 * Where the lifted line lands, under the row above it at depth - 1. Hidden rows among its new
 * siblings stay below a line moved down, as J, and above one moved up, as K; a collapsed section's
 * line stands for its run.
 */
export function dropPlace(order: Line[], lifted: Moving, before: Line[], depth = level(lifted)): Drop | undefined {
	if (isTop(lifted)) return topPlace(order, lifted, before);
	const now = shape(order);
	const was = shape(before);
	if (now.join('\n') === was.join('\n') && depth === level(lifted)) return undefined;
	const i = order.findIndex((l) => l.key === lifted.key);
	let h = i - 1;
	while (h >= 0 && order[h].kind !== 'header') h--;
	if (i < 0 || h < 0) return undefined;
	const header = order[h] as Header;
	const id = lifted.row.task.id;
	const all = header.category.tasks;
	const at = all.findIndex((t) => t.id === id);
	const tasks = at < 0 ? all : [...all.slice(0, at), ...all.slice(blockEnd(all, at))];
	if (header.folded) return { id, cat: header.cat, parent: '', before: tasks.find((t) => !t.parent_id)?.id ?? '', unfold: true };
	let parent: Moving | undefined;
	let prev: Moving | undefined;
	for (let j = i - 1; j > h && !parent; j--) {
		const l = order[j];
		if (!moving(l)) continue;
		if (level(l) < depth) parent = l;
		else if (level(l) === depth) prev ??= l;
	}
	const below = order[i + carried(before, lifted.key).length];
	const next = moving(below) && level(below) === depth ? below : undefined;
	const index = (l: Moving) => tasks.findIndex((t) => t.id === l.row.task.id);
	const p = parent ? index(parent) : -1;
	const start = p + 1;
	const end = p < 0 ? tasks.length : blockEnd(tasks, p);
	const to = next && index(next) >= 0 ? index(next) : end;
	const past = (l: Moving) => {
		const k = index(l);
		if (k < 0) return to;
		return l.kind === 'row' ? blockEnd(tasks, k) : k + 1 + (l.revealed ? 0 : l.count);
	};
	const from = prev ? Math.min(past(prev), to) : start;
	const slot = now.indexOf(lifted.key) > was.indexOf(lifted.key) ? from : to;
	// A run of loose rows ends where the next note starts, not at the end of the project.
	const last = parent ? '' : (header.category.next ?? '');
	return { id, cat: header.cat, parent: parent?.row.task.id ?? '', before: tasks[slot]?.id ?? last, unfold: false };
}
