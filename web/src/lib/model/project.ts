import type { Answer, Category, ClashRename, Project, Status, Task } from '#lib/core/types.ts';

export const statuses: Status[] = ['todo', 'in_progress', 'completed', 'cancelled'];

export function statusLabel(status: string): string {
	return { todo: 'Todo', in_progress: 'In Progress', completed: 'Completed', cancelled: 'Cancelled' }[status] ?? status;
}

/** What status.cycle steps to. */
export function nextStatus(status: string): Status {
	return ({ todo: 'in_progress', in_progress: 'completed', completed: 'cancelled' } as Record<string, Status>)[status] ?? 'todo';
}

/** Medium is the missing field (docs/file-format.md), most urgent first. */
export const priorities = ['critical', 'high', '', 'low', 'trivial'];

export function priorityOf(task: Task): string {
	return task.priority === 'medium' ? '' : (task.priority ?? '');
}

export function priorityLabel(priority: string): string {
	return priority === '' ? 'Medium' : priority[0].toUpperCase() + priority.slice(1);
}

/** Red for up, teal for down: the phone's marks. */
export function priorityTone(priority: string): 'up' | 'down' | '' {
	if (priority === 'critical' || priority === 'high') return 'up';
	if (priority === 'low' || priority === 'trivial') return 'down';
	return '';
}

export const tags = ['green', 'blue', 'magenta', 'cyan'];

/** A diamond mark from a file written before the four dots reads as its colour's dot. */
export function tagDot(color: string | undefined): string {
	return (color ?? '').replace(/-diamond$/, '');
}

export function tagLabel(color: string): string {
	const dot = tagDot(color);
	return dot === '' ? 'None' : dot[0].toUpperCase() + dot.slice(1);
}

/** What `t` gives the row, as the TUI's tag.cycle does: a round starting at the first dot no other open task of the category wears, ending on none. */
export function nextTag(cat: Category, row: Task): string {
	const open = new Map<string, number>();
	for (const t of cat.tasks) {
		if (t.id === row.id || isLine(t) || !t.tag_color || finished(t)) continue;
		open.set(tagDot(t.tag_color), (open.get(tagDot(t.tag_color)) ?? 0) + 1);
	}
	let free = tags[0];
	for (const c of tags) {
		if ((open.get(c) ?? 0) < (open.get(free) ?? 0)) free = c;
		if (!open.get(c)) {
			free = c;
			break;
		}
	}
	const now = tagDot(row.tag_color);
	if (now === '') return free;
	const at = tags.indexOf(now);
	if (at < 0) return '';
	const next = tags[(at + 1) % tags.length];
	return next === free ? '' : next;
}

export const isLine = (t: Task) => (t.kind ?? '') !== '';
export const isNote = (t: Task) => t.kind === 'note';
export const isSeparator = (t: Task) => t.kind === 'separator';
export const finished = (t: Task) => t.status === 'completed' || t.status === 'cancelled';

export function category(project: Project, id: string): Category | undefined {
	return project.categories.find((c) => c.id === id);
}

export function find(project: Project, taskId: string): { cat: Category; task: Task } | undefined {
	for (const cat of project.categories) {
		const task = cat.tasks.find((t) => t.id === taskId);
		if (task) return { cat, task };
	}
	return undefined;
}

const versionPattern = /\bv?\d+\.\d+(?:\.\d+)?/g;

/** The name holds a version as internal/domain reads one: v1.2 or 1.2.3, not the start of 1.2.3.4. */
export function hasVersion(name: string): boolean {
	for (const m of name.matchAll(versionPattern)) {
		const rest = name.slice(m.index + m[0].length);
		if (!(rest.length >= 2 && rest[0] === '.' && rest[1] >= '0' && rest[1] <= '9')) return true;
	}
	return false;
}

/** The TUI picker's grouping: groups match trimmed and case-insensitive, "" is no group. */
export function groupKey(project: Project): string {
	return (project.group ?? '').trim().toLowerCase();
}

const collator = new Intl.Collator(undefined, { sensitivity: 'base' });

/** The order every surface shares (app.RankProjects): pinned first, then the last change, newest first, then the name. */
export function rankProjects(projects: Project[]): Project[] {
	const changed = (p: Project) => Date.parse(p.updated_at) || 0;
	return [...projects].sort(
		(a, b) => Number(b.pinned ?? false) - Number(a.pinned ?? false) || changed(b) - changed(a) || collator.compare(a.name, b.name) || a.id.localeCompare(b.id)
	);
}

export type Workspace = { key: string; name: string; count: number };

/** The workspaces in use by name, "Other" (no group) last, each spelt as its first project has it. */
export function workspaces(projects: Project[]): Workspace[] {
	const seen = new Map<string, Workspace>();
	for (const p of projects) {
		const key = groupKey(p);
		const w = seen.get(key);
		if (w) w.count++;
		else seen.set(key, { key, name: key === '' ? 'Other' : (p.group ?? '').trim(), count: 1 });
	}
	return [...seen.values()].sort((a, b) => Number(a.key === '') - Number(b.key === '') || collator.compare(a.name, b.name));
}

/** The workspace on screen: the one chosen while it still holds projects, else the open project's, else the first. */
export function workspaceOf(projects: Project[], chosen: string | undefined, current: string): string {
	const all = workspaces(projects);
	if (chosen !== undefined && all.some((w) => w.key === chosen)) return chosen;
	const open = projects.find((p) => p.id === current);
	if (open) return groupKey(open);
	return all[0]?.key ?? '';
}

/** The category IDs in the order a reverse leaves them: each of the pinned and unpinned runs flipped, the pinned ones ahead. */
export function reversedCategories(project: Project): string[] {
	const flipped = [...project.categories].reverse();
	return [...flipped.filter((c) => c.pinned), ...flipped.filter((c) => !c.pinned)].map((c) => c.id);
}

/** The groups in use, in the order of projects, each spelt as its first project has it. */
export function projectGroups(projects: Project[]): string[] {
	const seen = new Map<string, string>();
	for (const p of projects) {
		const key = groupKey(p);
		if (key !== '' && !seen.has(key)) seen.set(key, (p.group ?? '').trim());
	}
	return [...seen.values()];
}

/** How long ago, as the drawer's rows say it: "now", "5 min", "2 h", "Yesterday", "3 d", "2 w", "4 mo", "1 y". */
export function since(iso: string, now: number): string {
	const t = Date.parse(iso);
	if (Number.isNaN(t)) return '';
	const min = Math.floor(Math.max(0, now - t) / 60_000);
	if (min < 1) return 'now';
	if (min < 60) return `${min} min`;
	const h = Math.floor(min / 60);
	if (h < 24) return `${h} h`;
	const d = Math.floor(h / 24);
	if (d === 1) return 'Yesterday';
	if (d < 7) return `${d} d`;
	if (d < 30) return `${Math.floor(d / 7)} w`;
	if (d < 365) return `${Math.floor(d / 30)} mo`;
	return `${Math.floor(d / 365)} y`;
}

function taskCount(cat: Category): number {
	return cat.tasks.filter((t) => !isLine(t)).length;
}

function goesToo(...counts: [number, string, string][]): string {
	const parts = counts.filter(([n]) => n > 0).map(([n, one, many]) => `${n} ${n === 1 ? one : many}`);
	if (parts.length === 0) return '';
	const single = parts.length === 1 && counts.find(([n]) => n > 0)![0] === 1;
	return `Its ${parts.join(' and ')} ${single ? 'goes' : 'go'} too.`;
}

/** What deleting a category takes with it, in the TUI's words. */
export function deletedWith(cat: Category): string {
	return goesToo([taskCount(cat), 'task', 'tasks']);
}

export function projectDeletedWith(p: Project): string {
	const tasks = p.categories.reduce((n, c) => n + taskCount(c), 0);
	return goesToo([p.categories.length, 'category', 'categories'], [tasks, 'task', 'tasks']);
}

export type ClashOption = { label: string; renames: ClashRename[] };

/** What frees a taken category name, in the TUI chooser's order; a rename with no cat is the edited category's own. */
export function clashOptions(clash: NonNullable<Answer['clash']>, name: string): ClashOption[] {
	const options: ClashOption[] = [];
	if (clash.shift_up?.length) options.push({ label: `Shift up: ${describeRenames(clash.shift_up)}`, renames: clash.shift_up });
	if (clash.shift_down?.length) options.push({ label: `Shift down: ${describeRenames(clash.shift_down)}`, renames: clash.shift_down });
	if (clash.up) options.push({ label: `Up to “${clash.up}”`, renames: [{ to: clash.up }] });
	if (clash.down) options.push({ label: `Down to “${clash.down}”`, renames: [{ to: clash.down }] });
	options.push({ label: `Name it “${clash.this}”`, renames: [{ to: clash.this }] });
	if (!clash.shift_up?.length && !clash.shift_down?.length) {
		options.push({ label: `Rename the other to “${clash.other}”`, renames: [{ cat: clash.taken, to: clash.other }, { to: name }] });
	}
	return options;
}

/** A cascade in words, the edited category's own rename last: "4 → 5, then 3 → 4". */
export function describeRenames(renames: ClashRename[]): string {
	return renames
		.map((r, i) => {
			const [from, to] = r.from ? changing(r.from, r.to) : ['new', r.to];
			const step = `${shorten(from)} → ${shorten(to)}`;
			return i === renames.length - 1 && i > 0 ? `then ${step}` : step;
		})
		.join(', ');
}

function shorten(s: string): string {
	const runes = [...s];
	return runes.length <= 14 ? s : runes.slice(0, 14).join('') + '…';
}

/** The two names without the text they share around the number that differs. */
function changing(from: string, to: string): [string, string] {
	const a = [...from];
	const b = [...to];
	const digit = (c: string | undefined) => c !== undefined && c >= '0' && c <= '9';
	let i = 0;
	while (i < a.length && i < b.length && a[i] === b[i]) i++;
	while (i > 0 && digit(a[i - 1])) i--;
	const ra = a.slice(i);
	const rb = b.slice(i);
	let j = 0;
	while (j < ra.length && j < rb.length && ra[ra.length - 1 - j] === rb[rb.length - 1 - j]) j++;
	while (j > 0 && digit(ra[ra.length - j])) j--;
	return [ra.slice(0, ra.length - j).join(''), rb.slice(0, rb.length - j).join('')];
}
