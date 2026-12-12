import type { Core } from '#lib/core/core.ts';
import type { MarkdownDoc, MarkdownKind, MarkdownOp, MarkdownRange, MarkdownRendered } from '#lib/core/types.ts';

let core: Core | undefined;

export function useMarkdown(c: Core): void {
	core = c;
}

/** A run of text with the same styling: what covers it, whether it is a marker, where it links. */
export type Piece = { text: string; kinds: MarkdownKind[]; dim: boolean; href?: string };

type Cover = { kind: MarkdownKind; start: number; end: number; href?: string };

function slice(text: string, covers: Cover[], dims: MarkdownRange[]): Piece[] {
	const cuts = new Set([0, text.length]);
	for (const c of covers) {
		cuts.add(c.start);
		cuts.add(c.end);
	}
	for (const [a, b] of dims) {
		cuts.add(a);
		cuts.add(b);
	}
	const at = [...cuts].filter((n) => n >= 0 && n <= text.length).sort((a, b) => a - b);
	const out: Piece[] = [];
	for (let i = 0; i + 1 < at.length; i++) {
		const [from, to] = [at[i], at[i + 1]];
		const under = covers.filter((c) => c.start <= from && to <= c.end);
		const link = under.find((c) => c.href);
		out.push({
			text: text.slice(from, to),
			kinds: under.map((c) => c.kind),
			dim: dims.some(([a, b]) => a <= from && to <= b),
			href: link?.href
		});
	}
	return out;
}

/** A description as typed: every character kept, the markers flagged to be dimmed. Plain when the core isn't up. */
export function editable(text: string): Piece[] {
	if (text === '') return [];
	if (!core) return [{ text, kinds: [], dim: false }];
	const doc: MarkdownDoc = core.tokenize(text);
	const covers: Cover[] = [];
	const dims: MarkdownRange[] = [];
	for (const l of doc.lines) {
		if (l.block) covers.push({ kind: l.block, start: l.start, end: l.end });
		dims.push(...(l.marks ?? []));
		for (const s of l.spans ?? []) {
			covers.push({ kind: s.kind, start: s.start, end: s.end, href: s.href });
			dims.push(...(s.marks ?? []));
		}
	}
	return slice(text, covers, dims);
}

/** A description as read: no markers, bullets and boxes drawn as glyphs. Plain when the core isn't up. */
export function readable(text: string): Piece[] {
	if (!core || text === '') return text === '' ? [] : [{ text, kinds: [], dim: false }];
	const r: MarkdownRendered = core.render(text);
	return slice(
		r.text,
		(r.spans ?? []).map((s) => ({ kind: s.kind, start: s.start, end: s.end, href: s.href })),
		[]
	);
}

/** The checkboxes done and in all. */
export function progress(text: string): { done: number; total: number } {
	if (!core || !text.includes('[')) return { done: 0, total: 0 };
	return core.counts(text);
}

export type Edit = { text: string; start: number; end: number };

/** What a markdown key does to the text and selection, undefined when the key should do its own thing. */
export function edit(op: MarkdownOp, text: string, start: number, end: number, arg = ''): Edit | undefined {
	if (!core) return undefined;
	const r = core.markdownEdit(op, text, start, end, arg);
	return r.ok ? { text: r.text, start: r.start, end: r.end } : undefined;
}

/** A target a browser can open: the others are paths and names only the file's machine knows. */
export function opens(href: string | undefined): boolean {
	return !!href && /^(https?:\/\/|mailto:)/i.test(href);
}
