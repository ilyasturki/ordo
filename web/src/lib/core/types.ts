/** A project as the app reads it: a schema 6 file's rows (docs/file-format.md), cut into the groups the list draws. */
export type Project = {
	schema?: number;
	id: string;
	name: string;
	group?: string;
	pinned?: boolean;
	created_at: string;
	updated_at: string;
	categories: Category[];
	/** The file's rows in tree order, each top-level row followed by the rows under it. */
	tasks?: Task[];
};

/**
 * A group of the list: a top-level note and the rows under it, whose direct rows have no parent_id here, or
 * a run of top-level rows between two notes, which has no header (`loose`, id `loose-<first row>`).
 * `last` is the run's last top-level row and `next` the top-level row after it, "" at the end.
 */
export type Category = {
	id: string;
	name: string;
	created_at: string;
	updated_at?: string;
	pinned?: boolean;
	tasks: Task[];
	loose?: boolean;
	last?: string;
	next?: string;
};

export type Status = 'todo' | 'in_progress' | 'completed' | 'cancelled';

export type Task = {
	id: string;
	parent_id?: string;
	title: string;
	status: Status;
	created_at: string;
	updated_at: string;
	priority?: string;
	completion_date?: string;
	description?: string;
	kind?: '' | 'note' | 'separator';
	tag_color?: string;
	pinned?: boolean;
};

/** operations.Op: one edit, by the IDs of the rows it touches. */
export type Op = {
	action: string;
	ids?: string[];
	new?: string;
	cat?: string;
	parent?: string;
	before?: string;
	value?: string;
	title?: string;
	text?: string;
	base?: string;
	keep?: boolean;
	reverse?: boolean;
	up?: boolean;
	lines?: string[];
	rows?: Task[];
	cats?: Category[];
	base_title?: string;
};

export type Verdict = 'applied' | 'unchanged' | 'conflict' | 'gone' | 'refused';

/** One step of a clash's cascade; no cat is the edited category itself. */
export type ClashRename = { cat?: string; from?: string; to: string };

/** core.Answer. */
export type Answer = {
	status: Verdict;
	msg?: string;
	row?: string;
	saved?: boolean;
	theirs?: string;
	clash?: {
		taken: string;
		this: string;
		other: string;
		up?: string;
		down?: string;
		shift_up?: ClashRename[];
		shift_down?: ClashRename[];
		shift_up_label?: string;
		shift_down_label?: string;
	};
	/** The op that carries the edit to a server, set when it applied. */
	queue?: Op;
	/** The ops that take the edit back, set when it applied. */
	undo?: Op[];
};

/** markdown.Range: [start, end) in UTF-16 units. */
export type MarkdownRange = [number, number];

export type MarkdownKind =
	| 'heading' | 'quote' | 'list' | 'fence' | 'rule'
	| 'bold' | 'italic' | 'strike' | 'code' | 'link' | 'url' | 'image' | 'checkbox';

export type MarkdownSpan = { kind: MarkdownKind; start: number; end: number; marks?: MarkdownRange[]; href?: string };

export type MarkdownLine = {
	start: number;
	end: number;
	block?: MarkdownKind;
	level?: number;
	ordered?: boolean;
	task?: 'open' | 'done';
	marks?: MarkdownRange[];
	spans?: MarkdownSpan[];
};

/** markdown.Doc. */
export type MarkdownDoc = { lines: MarkdownLine[] };

/** markdown.Rendered. */
export type MarkdownRendered = { text: string; spans?: MarkdownSpan[] };

export type MarkdownOp = 'enter' | 'indent' | 'outdent' | 'checkbox' | 'bold' | 'italic' | 'strike' | 'code' | 'link' | 'type' | 'backspace';

/** markdown.Edit. */
export type MarkdownEdit = { text: string; start: number; end: number; ok: boolean };
