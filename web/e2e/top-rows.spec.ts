import { writeFileSync } from 'node:fs';
import type { Locator, Page, TestInfo } from '@playwright/test';
import { box, centre, drag, middle } from './drag';
import { expect, shoot, test } from './fixtures';
import { header, line, list, serverHas, start, top, withHouse } from './house';
import { createProject, phone, signInWithPassphrase } from './ordo';
import type { Served } from './serve';

test.use({ signedIn: false });
// Signing in starts the page again, which drops whatever it was still loading.
test.beforeEach(({ noise }) => noise(/NS_BINDING_ABORTED|net::ERR_ABORTED|cancelled/));

const name = 'TEST long';
const notes = Array.from({ length: 12 }, (_, i) => `Note ${i + 1}`);

/** Notes of twelve tasks each between a top-level task and another, far longer than the screen. */
async function withLong(page: Page, app: (p?: string) => string, build: string, served: Served, info: TestInfo, pinned = false) {
	const at = '2026-10-01T09:00:00Z';
	const row = (id: string, title: string, more: object = {}) => ({ id, title, status: 'todo', created_at: at, updated_at: at, ...more });
	const tasks = [
		...notes.flatMap((note, n) => [
			row(`n${n}`, note, { kind: 'note', status: '', ...(pinned && n === 0 && { pinned: true }) }),
			...Array.from({ length: 12 }, (_, i) => row(`n${n}-${i}`, `${note} task ${i + 1}`, { parent_id: `n${n}` }))
		]),
		row('last', 'At the end')
	];
	const file = info.outputPath('long.json');
	writeFileSync(file, JSON.stringify({ schema: 6, id: '0rd0-web-long', name, created_at: at, updated_at: at, tasks }));
	served.add(file);
	await signInWithPassphrase(page, app, build, served, name);
}

const rowsOf = (order: string[]) => [...order.map((n) => `${n}:`), 'At the end'];
const landed = (served: Served, order: string[]) => expect.poll(() => top(served, name), { timeout: 15_000 }).toEqual(rowsOf(order));

async function newNote(page: Page, title: string) {
	await page.getByRole('textbox', { name: 'New top-level note' }).fill(title);
	await page.keyboard.press('Enter');
}

/** The pixels between what one line draws and what the next does. */
async function gap(over: Locator, under: Locator) {
	const a = await box(over);
	const b = await box(under);
	return Math.round(b.y - (a.y + a.height));
}

const sheetOf = (page: Page) => page.getByRole('dialog', { name: 'New task' });

test('a row added at the top level is brought into sight, said, and undone at once', async ({ page, app, build, served }, info) => {
	await withLong(page, app, build, served, info);
	await page.getByRole('button', { name: 'Add a task' }).click();
	const sheet = sheetOf(page);
	await sheet.getByRole('button', { name: /^Place:/ }).click();
	await page.getByRole('menuitemradio', { name: 'Top level' }).click();
	await sheet.getByRole('button', { name: 'Priority' }).click();
	await page.getByRole('menuitemradio', { name: 'High' }).click();
	await sheet.getByRole('textbox', { name: 'New task' }).fill('TEST far away');
	await page.keyboard.press('Enter');
	await expect(sheet.getByRole('textbox', { name: 'New task' })).toHaveValue('');
	await page.keyboard.press('Escape');
	await expect(sheet).toBeHidden();

	const added = list(page, name).getByRole('link', { name: /^TEST far away/ });
	await expect(added).toBeInViewport();
	await expect(page.getByRole('status')).toContainText('Added “TEST far away” at the top level');
	await shoot(page, 'added-at-top', info.project.name, { fullPage: false });
	await page.getByRole('status').getByRole('button', { name: 'Undo' }).click();
	await expect(added).toHaveCount(0);
	await landed(served, notes);
});

test('from the overview the list shows the row added at the top level', async ({ page, app, build, served }, info) => {
	await withLong(page, app, build, served, info);
	await page.getByRole('button', { name: 'Overview', exact: true }).click();
	await page.getByRole('button', { name: 'Add a task' }).click();
	const sheet = sheetOf(page);
	await sheet.getByRole('button', { name: /^Place:/ }).click();
	await page.getByRole('menuitemradio', { name: 'Top level' }).click();
	await sheet.getByRole('textbox', { name: 'New task' }).fill('TEST from overview');
	await sheet.getByRole('button', { name: 'Save' }).click();
	await expect(sheet.getByRole('textbox', { name: 'New task' })).toHaveValue('');
	await page.keyboard.press('Escape');
	await expect(list(page, name).getByRole('link', { name: 'TEST from overview' })).toBeInViewport();
	await expect(page.getByRole('status')).toContainText('at the top level');
});

test('a run of top-level rows sits 40px clear of the notes, open, folded and dragged', async ({ page, app, build, served }, info) => {
	if (!phone(info)) await page.setViewportSize({ width: 1280, height: 900 });
	else await page.setViewportSize({ width: 390, height: 844 });
	await withHouse(page, app, build, served);
	const rule = list(page).locator('[data-key="t:rule"]');
	const bulbs = line(page, 'Buy light bulbs');

	// A separator has its own 24 above and 16 below; the space around the run is 40 in all.
	expect(await gap(line(page, 'Repaint the cupboards'), rule)).toBe(40);
	expect(await gap(rule, list(page).locator('[data-key="c:garden"]'))).toBe(40);
	expect(await gap(list(page).locator('[data-key="t:compost"]'), bulbs)).toBe(40);
	expect(await gap(bulbs, list(page).locator('[data-key="c:garage"]'))).toBe(40);
	await shoot(page, 'run-open', info.project.name);

	for (const note of ['Kitchen', 'Garden', 'Garage']) await page.getByRole('button', { name: `Fold ${note}` }).click();
	expect(await gap(list(page).locator('[data-key="c:garden"]'), bulbs)).toBe(40);
	expect(await gap(bulbs, list(page).locator('[data-key="c:garage"]'))).toBe(40);
	await shoot(page, 'run-folded', info.project.name);

	// A task dragged between two notes opens the same space on both sides, and the run it left closes up.
	const insurance = list(page).locator('[data-key="t:insurance"]');
	await centre(bulbs);
	const from = await box(bulbs);
	const to = await box(list(page).locator('[data-key="c:garden"]'));
	await drag(page, info, bulbs, middle(to) - 24 - middle(from), 400, async () => {
		const hole = list(page).locator('[data-hole]');
		// 16 under the separator's own, then the hole where the row lands, 40 above the note.
		await expect.poll(() => gap(rule, hole)).toBe(16);
		await expect.poll(() => gap(hole, list(page).locator('[data-key="c:garden"]'))).toBe(40);
		await shoot(page, 'run-drag', info.project.name, { fullPage: false });
		// The run it left closes up: no space stays where it was.
		await expect.poll(() => gap(list(page).locator('[data-key="c:garden"]'), list(page).locator('[data-key="c:garage"]'))).toBeLessThan(16);
	});
	await expect.poll(async () => (await top(served)).indexOf('Buy light bulbs'), { timeout: 15_000 }).toBeLessThan(5);
	expect(await gap(insurance, list(page).locator('[data-key="c:kitchen"]'))).toBe(40);
});

test('a new note from the top-level rows page lands above the first row on screen', async ({ page, app, build, served }, info) => {
	await withLong(page, app, build, served, info);
	await page.setViewportSize({ width: page.viewportSize()!.width, height: 500 });
	await page.getByRole('button', { name: 'More options' }).click();
	await page.getByRole('menuitem', { name: 'Top-level rows' }).click();
	const rows = page.getByRole('list', { name: 'Top-level rows' });
	await rows.locator('[data-line="n5"]').evaluate((el) => {
		el.scrollIntoView({ block: 'start' });
		// Clear of the sticky bar.
		let scroller: Element | null = el.parentElement;
		while (scroller && !/auto|scroll/.test(getComputedStyle(scroller).overflowY)) scroller = scroller.parentElement;
		(scroller ?? document.scrollingElement!).scrollBy(0, -el.closest('article')!.querySelector('header')!.offsetHeight);
	});
	await page.getByRole('button', { name: 'New top-level note' }).click();
	await newNote(page, 'TEST rows');
	await landed(served, notes.toSpliced(5, 0, 'TEST rows'));
});

test('a new note from the overview lands above the first note on screen, under the pinned ones', async ({ page, app, build, served }, info) => {
	await withLong(page, app, build, served, info, true);
	await page.getByRole('button', { name: 'Overview', exact: true }).click();
	const overview = page.getByRole('region', { name: 'Overview' });
	await expect(overview).toBeVisible();
	const add = async (title: string) => {
		await page.getByRole('button', { name: 'More options' }).click();
		await page.getByRole('menuitem', { name: 'New top-level note' }).click();
		await newNote(page, title);
	};
	await add('TEST under the pin');
	await landed(served, notes.toSpliced(1, 0, 'TEST under the pin'));

	await page.getByRole('button', { name: 'Overview', exact: true }).click();
	await page.setViewportSize({ width: page.viewportSize()!.width, height: 500 });
	await overview.getByRole('region', { name: 'Note 12' }).evaluate((el) => el.scrollIntoView({ block: 'end' }));
	const first = await page.evaluate(() => {
		const from = document.querySelector('[aria-label="Tasks"] > header')!.getBoundingClientRect().bottom;
		return [...document.querySelectorAll('[data-card]')]
			.filter((c) => c.getBoundingClientRect().bottom > from && c.getBoundingClientRect().top < innerHeight)
			.map((c) => c.getAttribute('aria-label')!)
			.filter((l) => l.startsWith('Note '))
			.sort((a, b) => Number(a.slice(5)) - Number(b.slice(5)))[0];
	});
	expect(first).not.toBe('Note 1');
	await add('TEST in sight');
	const order = notes.toSpliced(1, 0, 'TEST under the pin');
	await landed(served, order.toSpliced(order.indexOf(first), 0, 'TEST in sight'));
});

test('a new note never lands after a run of top-level rows at the end', async ({ page, app, build, served }, info) => {
	test.skip(phone(info), 'the selection that puts that run in sight is the wide screen’s');
	await withLong(page, app, build, served, info);
	await list(page, name).getByRole('link', { name: 'At the end' }).click();
	await page.keyboard.press('Escape');
	await page.keyboard.press('A');
	await newNote(page, 'TEST not last');
	await landed(served, [...notes, 'TEST not last']);
});

test('a pinned note’s menu offers no note above it, and its separators read above then inside', async ({ page, app, build, served }, info) => {
	await withHouse(page, app, build, served);
	await header(page, 'Garden').click();
	const menu = page.getByRole('dialog', { name: 'Top-level note' });
	await expect(menu.getByRole('button', { name: /separator/i })).toHaveText(['Add separator above', 'Add separator inside']);
	await expect(menu.getByRole('button', { name: 'New top-level note above' })).toBeVisible();
	await menu.getByRole('button', { name: 'Pin', exact: true }).click();
	await expect.poll(async () => (await top(served))[0], { timeout: 15_000 }).toBe('Garden:');
	await header(page, 'Garden').click();
	await expect(menu.getByRole('button', { name: 'Add separator above' })).toBeVisible();
	await expect(menu.getByRole('button', { name: 'New top-level note above' })).toHaveCount(0);
	await shoot(page, 'pinned-menu', info.project.name, { fullPage: false });
	await page.keyboard.press('Escape');
	if (phone(info)) return;
	await page.keyboard.press('?');
	await expect(page.getByRole('dialog', { name: 'Keyboard shortcuts' })).toContainText('add a separator: above from a note’s title, else inside');
});

test('under a filter the add sheet still closes on escape, and the hidden line keeps its distance', async ({ page, app, build, served }, info) => {
	await withHouse(page, app, build, served);
	await page.getByRole('button', { name: 'Filter', exact: true }).click();
	const filter = page.getByRole('dialog', { name: 'Filter' });
	await filter.getByRole('button', { name: 'High' }).click();
	await page.keyboard.press('Escape');
	await expect(filter).toBeHidden();
	const hidden = list(page).getByRole('button', { name: '1 hidden by the filter' });
	// The run above the second note holds the bulbs alone, which the filter hides.
	const run = list(page).locator('[data-key="h:loose-bulbs"]');
	await expect(hidden.first()).toBeVisible();
	expect(await gap(list(page).locator('[data-key="h:garden"]'), run)).toBe(40);
	await shoot(page, 'filtered-run', info.project.name);

	await page.getByRole('button', { name: 'Add a task' }).click();
	await sheetOf(page).getByRole('textbox', { name: 'New task' }).fill('TEST hidden');
	await expect(sheetOf(page)).toContainText('Clear the filter to add a task here');
	await page.keyboard.press('Escape');
	await expect(sheetOf(page)).toBeHidden();
	await expect(page.getByRole('status')).toContainText('Clear the filter to add a task here');
	await serverHas(served, start);
});

test('a blank separator’s menu is titled, and escape gives a sheet’s menu back to its chip', async ({ page, app, build, served }, info) => {
	await withHouse(page, app, build, served);
	await page.getByRole('button', { name: 'Add a task' }).click();
	const sheet = sheetOf(page);
	for (const [button, menu] of [[/^Place:/, 'Place'], [/^Priority/, 'Priority'], [/^Colour/, 'Colour']] as const) {
		const chip = sheet.getByRole('button', { name: button });
		await chip.click();
		await expect(page.getByRole('menu', { name: menu })).toBeVisible();
		await page.keyboard.press('Escape');
		await expect(page.getByRole('menu', { name: menu })).toBeHidden();
		await expect(chip).toBeFocused();
	}
	await page.keyboard.press('Escape');

	await page.getByRole('button', { name: 'More options' }).click();
	await page.getByRole('menuitem', { name: 'Top-level rows' }).click();
	await page.getByRole('button', { name: 'Edit Separator' }).click();
	await expect(page.getByRole('dialog', { name: 'Separator label' }).getByRole('heading')).toHaveText('Separator');
	await shoot(page, 'separator-menu', info.project.name, { fullPage: false });
});

test('a project with no note says it is empty and offers a task first', async ({ page, app, build, served }, info) => {
	await withHouse(page, app, build, served);
	await createProject(page, 'TEST empty');
	const tasks = page.getByRole('region', { name: 'Tasks' });
	await expect(tasks.getByText('This project is empty')).toBeVisible();
	await expect(tasks.getByRole('button', { name: /^New (task|top-level note)$/ })).toHaveText(['New task', 'New top-level note']);
	await shoot(page, 'empty-project', info.project.name);
	await tasks.getByRole('button', { name: 'New task' }).click();
	await sheetOf(page).getByRole('textbox', { name: 'New task' }).fill('TEST first');
	await page.keyboard.press('Enter');
	await serverHas(served, ['TEST first'], 'TEST empty');
});
