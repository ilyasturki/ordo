import { writeFileSync } from 'node:fs';
import type { Page, TestInfo } from '@playwright/test';
import { expect, shoot, test } from './fixtures';
import { serverHas, top } from './house';
import { createProject, phone, signInWithPassphrase } from './ordo';
import type { Served } from './serve';

test.use({ signedIn: false });
// Signing in starts the page again, which drops whatever it was still loading.
test.beforeEach(({ noise }) => noise(/NS_BINDING_ABORTED|net::ERR_ABORTED|cancelled/));

const name = 'TEST long';
const notes = ['Alpha', 'Beta', 'Gamma', 'Delta'];

/** A project several screens long: a top-level task, then notes of twelve tasks each. */
async function withLong(page: Page, app: (p?: string) => string, build: string, served: Served, info: TestInfo) {
	const at = '2026-10-01T09:00:00Z';
	const row = (id: string, title: string, more: object = {}) => ({ id, title, status: 'todo', created_at: at, updated_at: at, ...more });
	const tasks = [
		row('first', 'On top'),
		...notes.flatMap((note) => [
			row(note, note, { kind: 'note', status: '' }),
			...Array.from({ length: 12 }, (_, i) => row(`${note}-${i}`, `${note} task ${i + 1}`, { parent_id: note }))
		])
	];
	const file = info.outputPath('long.json');
	writeFileSync(file, JSON.stringify({ schema: 6, id: '0rd0-web-long', name, created_at: at, updated_at: at, tasks }));
	served.add(file);
	await signInWithPassphrase(page, app, build, served, name);
}

const list = (page: Page) => page.getByRole('list', { name });
const header = (page: Page, note: string) => list(page).getByRole('button', { name: `${note}, top-level note menu` });
const row = (page: Page, title: string) => list(page).getByRole('link', { name: title, exact: true });

/** Scrolls until the bar names that note. */
async function bring(page: Page, note: string) {
	await row(page, `${note} task 1`).evaluate((el) => el.scrollIntoView({ block: 'start' }));
	await expect(page.getByRole('heading', { level: 1 })).toContainText(note);
}

async function newNote(page: Page, title: string) {
	const field = page.getByRole('textbox', { name: 'New top-level note' });
	await field.fill(title);
	await page.keyboard.press('Enter');
}

async function fromMenu(page: Page, title: string) {
	await page.getByRole('button', { name: 'More options' }).click();
	await page.getByRole('menuitem', { name: 'New top-level note' }).click();
	await newNote(page, title);
}

const rows = (order: string[]) => ['On top', ...order.map((n) => `${n}:`)];
const landed = (served: Served, order: string[]) => expect.poll(() => top(served, name), { timeout: 15_000 }).toEqual(rows(order));

test('a new top-level note lands above the one in sight, and shows', async ({ page, app, build, served }, info) => {
	await withLong(page, app, build, served, info);
	await bring(page, 'Gamma');
	await fromMenu(page, 'TEST new');
	await landed(served, ['Alpha', 'Beta', 'TEST new', 'Gamma', 'Delta']);
	await expect(header(page, 'TEST new')).toBeInViewport();
	await shoot(page, 'new-note', info.project.name, { fullPage: false });
});

test('from a note’s menu it lands above that note', async ({ page, app, build, served }, info) => {
	await withLong(page, app, build, served, info);
	await header(page, 'Alpha').click();
	await shoot(page, 'note-menu', info.project.name, { fullPage: false });
	await page.getByRole('button', { name: 'New top-level note above' }).click();
	await newNote(page, 'TEST above');
	await landed(served, ['TEST above', 'Alpha', 'Beta', 'Gamma', 'Delta']);
	await expect(header(page, 'TEST above')).toBeInViewport();
});

test('on a wide screen the selected row’s note counts while the row shows', async ({ page, app, build, served }, info) => {
	test.skip(phone(info), 'a phone names one note, in its bar');
	await withLong(page, app, build, served, info);
	await bring(page, 'Beta');
	await row(page, 'Beta task 12').click();
	await page.keyboard.press('Escape');
	await row(page, 'Beta task 11').evaluate((el) => el.scrollIntoView({ block: 'start' }));
	await expect(row(page, 'Beta task 12')).toBeInViewport();
	await expect(page.getByRole('heading', { level: 1 })).toContainText('Gamma');
	await fromMenu(page, 'TEST selected');
	await landed(served, ['Alpha', 'TEST selected', 'Beta', 'Gamma', 'Delta']);
	await expect(header(page, 'TEST selected')).toBeInViewport();
});

for (const way of ['menu', 'key'] as const)
	test(`a selected row scrolled out of sight is passed over, from the ${way}`, async ({ page, app, build, served }, info) => {
		test.skip(phone(info), 'a phone names one note, in its bar');
		await withLong(page, app, build, served, info);
		await row(page, 'Alpha task 1').click();
		await page.keyboard.press('Escape');
		await bring(page, 'Delta');
		await expect(row(page, 'Alpha task 1')).not.toBeInViewport();
		if (way === 'menu') await fromMenu(page, 'TEST far');
		else {
			await page.keyboard.press('Shift+A');
			await newNote(page, 'TEST far');
		}
		await landed(served, ['Alpha', 'Beta', 'Gamma', 'TEST far', 'Delta']);
		await expect(header(page, 'TEST far')).toBeInViewport();
		await shoot(page, `far-${way}`, info.project.name, { fullPage: false });
	});

test('a taken name asks, and the chosen one still lands in sight', async ({ page, app, build, served }, info) => {
	await withLong(page, app, build, served, info);
	await bring(page, 'Gamma');
	await fromMenu(page, 'Alpha');
	await page.getByRole('dialog', { name: '“Alpha” is taken' }).getByRole('button', { name: 'Name it “Alpha (2)”' }).click();
	await landed(served, ['Alpha', 'Beta', 'Alpha (2)', 'Gamma', 'Delta']);
	await expect(header(page, 'Alpha (2)')).toBeInViewport();
});

test('in an empty project it is first', async ({ page, app, build, served }, info) => {
	await withLong(page, app, build, served, info);
	await createProject(page, 'TEST empty');
	await page.getByRole('region', { name: 'Tasks' }).getByRole('button', { name: 'New top-level note' }).click();
	await newNote(page, 'TEST only');
	await serverHas(served, ['TEST only:'], 'TEST empty');
});

test('from the overview the list shows it', async ({ page, app, build, served }, info) => {
	await withLong(page, app, build, served, info);
	await page.getByRole('button', { name: 'Overview', exact: true }).click();
	await expect(page.getByRole('region', { name: 'Overview' })).toBeVisible();
	await fromMenu(page, 'TEST from overview');
	await expect(header(page, 'TEST from overview')).toBeInViewport();
	await expect.poll(async () => (await top(served, name)).includes('TEST from overview:'), { timeout: 15_000 }).toBe(true);
});
