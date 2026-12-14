import type { Category, Op, Project } from '#lib/core/types.ts';
import type { Line, RowLine } from './board';
import { isLoose, isSeparator, under } from './project';

/** Rows a card draws before it says how many more it holds. */
export const cut = 8;

export type Card = {
	cat: Category;
	/** Every row of the group the list shows, separators apart, in list order. */
	rows: RowLine[];
	/** The line the list scrolls to when the card's header is clicked. */
	key: string;
};

/** One card per group that holds rows, in the list's order. */
export function cards(lines: Line[], project: Project): Card[] {
	const byCat = new Map<string, RowLine[]>();
	for (const l of lines) {
		if (l.kind !== 'row' || isSeparator(l.row.task)) continue;
		byCat.set(l.cat, [...(byCat.get(l.cat) ?? []), l]);
	}
	return project.categories.filter((c) => byCat.has(c.id)).map((cat) => ({ cat, rows: byCat.get(cat.id)!, key: 'c:' + cat.id }));
}

/** Where a row dropped on a card lands: the end of the card's group, with the rows under it. */
export function moveOp(id: string, to: Category): Op {
	return { action: 'task.place', ids: [id], cat: under(to.id), parent: '', before: isLoose(to) ? (to.next ?? '') : '' };
}

/** The card a row sits in, by its id. */
export function cardOf(all: Card[], id: string): number {
	return all.findIndex((c) => c.rows.some((r) => r.row.task.id === id));
}

/** H or L: the row to the card before or after its own, in reading order. */
export function carry(all: Card[], id: string, by: -1 | 1): Op | undefined {
	const from = cardOf(all, id);
	const to = all[from + by];
	if (from < 0 || !to) return undefined;
	return moveOp(id, to.cat);
}
