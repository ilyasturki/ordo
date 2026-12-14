import type { Answer, MarkdownDoc, MarkdownEdit, MarkdownOp, MarkdownRendered, Op } from './types';

const rowsShape = 6;

export type Exports = {
	open(raw: string): string;
	import(raw: string): string;
	perform(pid: string, op: string, hidden?: string): string;
	replay(pid: string, op: string): string;
	project(pid: string): string | null;
	export(pid: string): string | null;
	setShape(shape: number): boolean;
	close(pid: string): void;
	tokenize(text: string): string;
	render(text: string): string;
	counts(text: string): string;
	markdownEdit(op: string, text: string, start: number, end: number, arg: string): string;
};

declare global {
	var Go: new () => {
		importObject: WebAssembly.Imports;
		run(i: WebAssembly.Instance): Promise<void>;
	};
	var ordoCore: Exports | undefined;
	var ordoReady: (() => void) | undefined;
}

/** The edits ordo runs, compiled from internal/core: the same code `ordo serve` replays a queue with. */
export class Core {
	readonly #x: Exports;

	constructor(x: Exports) {
		this.#x = x;
	}

	/** Has `project` and `export` answer in schema 6, the flat rows, instead of the categories the core starts in. */
	rows(): void {
		if (!this.#x.setShape(rowsShape)) throw new Error('ordo-wasm does not know the rows shape');
	}

	/** Holds a project as ordo reads its file; throws on one it can't. */
	open(raw: string): string {
		return held(this.#x.open(raw));
	}

	/** Holds a project file as a new project, the way `ordo import` adds one. */
	import(raw: string): string {
		return held(this.#x.import(raw));
	}

	/** Runs a user's edit, a shift stepping over the hidden rows. A project.create given no pid mints one and answers it as row. */
	perform(pid: string, op: Op, hidden?: string[]): Answer {
		const out = hidden ? this.#x.perform(pid, JSON.stringify(op), JSON.stringify(hidden)) : this.#x.perform(pid, JSON.stringify(op));
		return JSON.parse(out) as Answer;
	}

	/** Runs a queued or undo op again. */
	replay(pid: string, op: Op): Answer {
		return JSON.parse(this.#x.replay(pid, JSON.stringify(op))) as Answer;
	}

	/** The held project as compact JSON, null when it isn't held. */
	project(pid: string): string | null {
		return this.#x.project(pid);
	}

	/** The held project as ordo writes its file, null when it isn't held. */
	export(pid: string): string | null {
		return this.#x.export(pid);
	}

	close(pid: string): void {
		this.#x.close(pid);
	}

	/** The lines and inline spans of a description, offsets in UTF-16 units like a textarea's. */
	tokenize(text: string): MarkdownDoc {
		return JSON.parse(this.#x.tokenize(text)) as MarkdownDoc;
	}

	/** The description without its markers, styled spans over the new text. */
	render(text: string): MarkdownRendered {
		return JSON.parse(this.#x.render(text)) as MarkdownRendered;
	}

	/** The checkboxes done and in all. */
	counts(text: string): { done: number; total: number } {
		return JSON.parse(this.#x.counts(text)) as { done: number; total: number };
	}

	/** A markdown helper run on a selection; `ok` is false when the key should do its own thing. */
	markdownEdit(op: MarkdownOp, text: string, start: number, end: number, arg = ''): MarkdownEdit {
		return JSON.parse(this.#x.markdownEdit(op, text, start, end, arg)) as MarkdownEdit;
	}
}

function held(out: string): string {
	const { id, error } = JSON.parse(out) as { id?: string; error?: string };
	if (error !== undefined) {
		throw new Error(error);
	}
	return id ?? '';
}

/** Runs the Go program in an instance and waits for it to publish its calls. */
export async function start(go: InstanceType<typeof Go>, instance: WebAssembly.Instance): Promise<Core> {
	const ready = new Promise<void>((resolve) => {
		globalThis.ordoReady = resolve;
	});
	void go.run(instance);
	await ready;
	if (globalThis.ordoCore === undefined) {
		throw new Error('ordo-wasm started without its calls');
	}
	const core = new Core(globalThis.ordoCore);
	core.rows();
	return core;
}

let loading: Promise<Core> | undefined;

/** The core, fetched and started on first use: the landing never loads it. */
export function loadCore(): Promise<Core> {
	loading ??= import('./boot').then((boot) => boot.boot());
	return loading;
}
