import type { Locator, Page } from '@playwright/test';
import type { Task } from '../src/lib/core/types';
import { Api } from '../src/lib/sync/api';
import { expect } from './fixtures';
import { signInWithPassphrase } from './ordo';
import type { Served } from './serve';

/** A project whose tasks, separators and notes all sit at the top level somewhere. */
export const house = new URL('./toplevel.json', import.meta.url).pathname;

export async function withHouse(page: Page, app: (p?: string) => string, build: string, served: Served): Promise<void> {
	served.add(house);
	await signInWithPassphrase(page, app, build, served, 'House');
}

export const list = (page: Page, project = 'House') => page.getByRole('list', { name: project });

/** A task's or separator's line on the list, by its title. */
export const line = (page: Page, title: string): Locator => list(page).locator('[data-key^="t:"]').filter({ hasText: title });

export const header = (page: Page, name: string) => list(page).getByRole('button', { name: `${name}, top-level note menu` });

/** The server's copy of the project, each row indented under its parent: notes end in “:”, separators start with “—”. */
export async function outline(served: Served, project = 'House'): Promise<string[]> {
	const api = new Api({ server: served.url, token: await served.token(), cookie: false });
	const found = (await api.sync([], {}, {})).projects.map((p) => p.data as unknown as { name: string; tasks?: Task[] }).find((p) => p.name === project);
	const depth = new Map<string, number>();
	return (found?.tasks ?? []).map((t) => {
		depth.set(t.id, t.parent_id ? depth.get(t.parent_id)! + 1 : 0);
		const name = t.kind === 'separator' ? `—${t.title}` : t.kind === 'note' && !t.parent_id ? `${t.title}:` : t.title;
		return '  '.repeat(depth.get(t.id)!) + name;
	});
}

/** The queued op has reached the server and left it in this shape. */
export const serverHas = (served: Served, rows: string[], project = 'House') => expect.poll(() => outline(served, project), { timeout: 15_000 }).toEqual(rows);

/** The top-level rows alone, in order. */
export const top = async (served: Served, project = 'House') => (await outline(served, project)).filter((r) => !r.startsWith(' '));

export const start = [
	'Call the plumber',
	'Renew the home insurance',
	'Kitchen:',
	'  Fix the leaking tap',
	'  Order the worktop',
	'  —Later',
	'  Repaint the cupboards',
	'—',
	'Garden:',
	'  Prune the apple tree',
	'  Compost goes out on Tuesdays',
	'Buy light bulbs',
	'Garage:',
	'  Sort the paint tins'
];
