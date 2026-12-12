import { beforeAll, expect, it } from 'vitest';
import { nodeCore } from '#lib/core/node.ts';
import { edit, editable, opens, progress, readable, useMarkdown } from './markdown';

beforeAll(async () => useMarkdown(await nodeCore()));

const plain = (ps: { text: string }[]) => ps.map((p) => p.text).join('');

it('keeps every typed character and dims the markers', () => {
	const text = '# Hi **you** `x`';
	const pieces = editable(text);
	expect(plain(pieces)).toBe(text);
	expect(pieces.filter((p) => p.dim).map((p) => p.text)).toEqual(['# ', '**', '**', '`', '`']);
	expect(pieces.find((p) => p.text === 'you')?.kinds).toContain('bold');
});

it('reads without markers, with glyphs for bullets and boxes', () => {
	const pieces = readable('- [x] done **now**\nsee https://a.b/c');
	expect(plain(pieces)).toBe('• ☑ done now\nsee https://a.b/c');
	expect(pieces.find((p) => p.text === 'now')?.kinds).toContain('bold');
	expect(pieces.find((p) => p.text === 'https://a.b/c')?.href).toBe('https://a.b/c');
});

it('counts the checkboxes and offers only targets a browser opens as links', () => {
	expect(progress('- [x] a\n- [ ] b\n- [ ] c')).toEqual({ done: 1, total: 3 });
	expect(progress('no boxes')).toEqual({ done: 0, total: 0 });
	expect(opens('https://x.y')).toBe(true);
	expect(opens('docs/DESIGN.md')).toBe(false);
});

it('wraps a word and unwraps it again from the selection it leaves', () => {
	const bold = edit('bold', 'make this bold', 7, 7)!;
	expect(bold).toEqual({ text: 'make **this** bold', start: 7, end: 11 });
	expect(edit('bold', bold.text, bold.start, bold.end)?.text).toBe('make this bold');
	expect(edit('enter', 'plain', 5, 5)).toBeUndefined();
});
