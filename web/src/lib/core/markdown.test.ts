import { readFileSync } from 'node:fs';
import { expect, it } from 'vitest';
import { nodeCore } from './node';
import type { MarkdownOp } from './types';

type Tokenize = { name: string; text: string; doc: unknown; rendered: unknown; done?: number; total?: number };
type Edit = { name: string; op: MarkdownOp; arg?: string; text: string; start: number; end: number; result: unknown };

function fixture<T>(name: string): T[] {
	return JSON.parse(readFileSync(new URL(`../../../../testdata/markdown/${name}`, import.meta.url), 'utf8')) as T[];
}

it('tokenizes and renders as the shared fixtures say', async () => {
	const core = await nodeCore();
	for (const c of fixture<Tokenize>('tokenize.json')) {
		expect(core.tokenize(c.text), c.name).toEqual(c.doc);
		expect(core.render(c.text), c.name).toEqual(c.rendered);
		expect(core.counts(c.text), c.name).toEqual({ done: c.done ?? 0, total: c.total ?? 0 });
	}
});

it('edits as the shared fixtures say', async () => {
	const core = await nodeCore();
	for (const c of fixture<Edit>('edit.json')) {
		expect(core.markdownEdit(c.op, c.text, c.start, c.end, c.arg), c.name).toEqual(c.result);
	}
});
