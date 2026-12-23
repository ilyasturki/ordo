import type { Page, TestInfo } from '@playwright/test';
import { box, centre, drag, middle } from './drag';
import { expect, shoot, test } from './fixtures';
import { header, line, list, outline, serverHas, start, top, withHouse } from './house';
import { createProject, pane, phone } from './ordo';

test.use({ signedIn: false });
// Signing in starts the page again, which drops whatever it was still loading.
test.beforeEach(({ noise }) => noise(/NS_BINDING_ABORTED|net::ERR_ABORTED|cancelled/));

async function addAtTop(page: Page, title: string) {
	const sheet = page.getByRole('dialog', { name: 'New task' });
	await sheet.getByRole('button', { name: /^Place:/ }).click();
	const places = page.getByRole('menu', { name: 'Place' }).getByRole('menuitemradio');
	await expect(places.first()).toHaveText('Top level');
	await places.first().click();
	await sheet.getByRole('textbox', { name: 'New task' }).fill(title);
	await page.keyboard.press('Enter');
	await expect(sheet.getByRole('textbox', { name: 'New task' })).toHaveValue('');
	await page.keyboard.press('Escape');
	await expect(sheet).toBeHidden();
}

/** Opens a row of the list and, from its page or pane, the menu that moves it. */
async function moveMenu(page: Page, title: string) {
	await line(page, title).getByRole('link').click();
	await pane(page).getByRole('button', { name: /move to (a|another) top-level note$/ }).click();
	return page.getByRole('menu', { name: 'Move to' });
}

async function close(page: Page, info: TestInfo) {
	await pane(page).getByRole('button', { name: phone(info) ? 'Back' : 'Close' }).click();
	await expect(pane(page)).toBeHidden();
}

test('the add sheet offers the top level, where the task lands last', async ({ page, app, build, served }, info) => {
	await withHouse(page, app, build, served);
	await page.getByRole('button', { name: 'Add a task' }).click();
	await page.getByRole('dialog', { name: 'New task' }).getByRole('button', { name: /^Place:/ }).click();
	await expect(page.getByRole('menu', { name: 'Place' }).getByRole('menuitemradio')).toHaveText(['Top level', 'Kitchen', 'Garden', 'Garage']);
	await shoot(page, 'add-picker', info.project.name, { fullPage: false });
	await page.getByRole('menu', { name: 'Place' }).getByRole('menuitemradio', { name: 'Top level' }).click();
	await addAtTop(page, 'TEST read the meter');
	await serverHas(served, [...start, 'TEST read the meter']);
});

test('the top level is there in an empty project and in one holding only notes', async ({ page, app, build, served }, info) => {
	await withHouse(page, app, build, served);
	await createProject(page, 'TEST empty');
	await expect(page.getByText('This project is empty')).toBeVisible();
	await shoot(page, 'empty', info.project.name);
	await page.getByRole('button', { name: 'Add a task' }).click();
	await expect(page.getByRole('dialog', { name: 'New task' }).getByRole('button', { name: 'Place: Top level' })).toBeVisible();
	await addAtTop(page, 'TEST first');
	await serverHas(served, ['TEST first'], 'TEST empty');

	await createProject(page, 'TEST notes');
	await page.getByRole('region', { name: 'Tasks' }).getByRole('button', { name: 'New top-level note' }).click();
	await page.getByRole('textbox', { name: 'New top-level note' }).fill('TEST note');
	await page.keyboard.press('Enter');
	await serverHas(served, ['TEST note:'], 'TEST notes');
	await page.getByRole('button', { name: 'Add a task' }).click();
	await addAtTop(page, 'TEST after the note');
	await serverHas(served, ['TEST note:', 'TEST after the note'], 'TEST notes');
});

test('Move offers the top level to a task, a note and a separator inside a note, not to a row already there', async ({ page, app, build, served }, info) => {
	await withHouse(page, app, build, served);

	const first = await moveMenu(page, 'Call the plumber');
	await expect(first.getByRole('menuitem')).toHaveText(['Kitchen', 'Garden', 'Garage']);
	await page.keyboard.press('Escape');
	await close(page, info);

	for (const title of ['Fix the leaking tap', 'Later']) {
		await (await moveMenu(page, title)).getByRole('menuitem', { name: 'Top level' }).click();
		await expect(page.getByRole('status')).toContainText('Moved to the top level');
		await close(page, info);
	}
	// A note at the top level is a top-level note, which has no page: the list shows it.
	await (await moveMenu(page, 'Compost goes out')).getByRole('menuitem', { name: 'Top level' }).click();
	await expect(pane(page)).toBeHidden();
	await expect(header(page, 'Compost goes out on Tuesdays')).toBeVisible();
	await expect.poll(async () => (await top(served)).slice(-3), { timeout: 15_000 }).toEqual(['Fix the leaking tap', '—Later', 'Compost goes out on Tuesdays:']);

	if (!phone(info)) {
		await line(page, 'Sort the paint tins').getByRole('link').click();
		await page.keyboard.press('m');
		const sheet = page.getByRole('dialog', { name: 'Move to' });
		await sheet.getByRole('button', { name: 'Top level' }).click();
		await expect.poll(async () => (await top(served)).at(-1), { timeout: 15_000 }).toBe('Sort the paint tins');
	}
});

test('nothing reads Untitled: the runs have no title, and pages, search and filter say Top level', async ({ page, app, build, served }, info) => {
	await withHouse(page, app, build, served);
	await expect(list(page).getByRole('heading')).toHaveCount(3);
	const nowhere = () => expect(page.getByText('Untitled')).toHaveCount(0);
	await nowhere();
	await shoot(page, 'toplevel-list', info.project.name);

	await line(page, 'Buy light bulbs').getByRole('link').click();
	await expect(pane(page).getByRole('button', { name: 'At the top level, move to a top-level note' })).toContainText('Top level');
	await nowhere();
	await shoot(page, 'toplevel-task', info.project.name);
	await close(page, info);

	await page.getByRole('button', { name: 'Search' }).click();
	await page.getByRole('searchbox').or(page.getByRole('textbox', { name: 'Search' })).fill('bulbs');
	await expect(line(page, 'Buy light bulbs')).toBeVisible();
	await expect(line(page, 'Call the plumber')).toHaveCount(0);
	await nowhere();
	await shoot(page, 'toplevel-search', info.project.name);
	await page.getByRole('button', { name: 'Close search' }).click();

	await page.getByRole('button', { name: 'Filter', exact: true }).click();
	await expect(page.getByRole('dialog', { name: 'Filter' })).toBeVisible();
	await expect(page.getByRole('dialog', { name: 'Filter' }).getByRole('button', { name: /^Top level/ }).first()).toBeVisible();
	await nowhere();
	await shoot(page, 'toplevel-filter', info.project.name);
});

test('a top-level task or separator stays at the top level wherever it is dragged', async ({ page, app, build, served }, info) => {
	// A mouse reaches no line scrolled off the top, and the drags below cross the whole list.
	if (!phone(info)) await page.setViewportSize({ width: 1440, height: 1400 });
	await withHouse(page, app, build, served);
	const row = (id: string) => list(page).locator(`[data-key="t:${id}"]`);
	const dragTo = async (id: string, over: ReturnType<typeof line>, by: number, held?: () => Promise<void>) => {
		await centre(row(id));
		const from = await box(row(id));
		const to = await box(over);
		await drag(page, info, row(id), middle(to) + by - middle(from), 300, held);
	};

	await dragTo('bulbs', header(page, 'Garden'), 0);
	await expect.poll(async () => (await top(served)).slice(-4), { timeout: 15_000 }).toEqual(['—', 'Buy light bulbs', 'Garden:', 'Garage:']);

	// Into the middle of a note's rows: it lands between two notes, never inside.
	await dragTo('insurance', line(page, 'Order the worktop'), 8, async () => {
		await expect(list(page).locator('[data-hole]')).toBeVisible();
		await shoot(page, 'toplevel-drag', info.project.name, { fullPage: false });
	});
	await expect.poll(async () => (await top(served)).indexOf('Renew the home insurance'), { timeout: 15_000 }).toBeGreaterThan(1);
	expect((await outline(served)).filter((r) => r.includes('insurance'))).toEqual(['Renew the home insurance']);

	// Above the first note, and to the very top.
	await dragTo('bulbs', line(page, 'Call the plumber'), -16);
	await expect.poll(async () => (await top(served))[0], { timeout: 15_000 }).toBe('Buy light bulbs');

	// A separator, to the end.
	await dragTo('rule', line(page, 'Sort the paint tins'), 40);
	await expect.poll(async () => (await top(served)).at(-1), { timeout: 15_000 }).toBe('—');
	expect((await outline(served)).at(-1)).toBe('—');
});

test('the top-level rows page lists every row, and moves, renames and deletes one', async ({ page, app, build, served }, info) => {
	await withHouse(page, app, build, served);
	await page.getByRole('button', { name: 'More options' }).click();
	await page.getByRole('menuitem', { name: 'Top-level rows' }).click();
	const rows = page.getByRole('list', { name: 'Top-level rows' }).getByRole('listitem');
	await expect(rows).toHaveText(['Call the plumber', 'Renew the home insurance', 'Kitchen', '', 'Garden', 'Buy light bulbs', 'Garage']);
	await shoot(page, 'top-level-rows', info.project.name);

	await page.getByRole('button', { name: 'Move Buy light bulbs up' }).click();
	await serverHasTop(['Call the plumber', 'Renew the home insurance', 'Kitchen:', '—', 'Buy light bulbs', 'Garden:', 'Garage:']);

	await page.getByRole('button', { name: 'Edit Buy light bulbs' }).click();
	await page.getByRole('button', { name: 'Pin' }).click();
	await serverHasTop(['Buy light bulbs', 'Call the plumber', 'Renew the home insurance', 'Kitchen:', '—', 'Garden:', 'Garage:']);

	await page.getByRole('button', { name: 'Edit Separator' }).click();
	await page.getByRole('button', { name: 'Delete separator' }).click();
	await serverHasTop(['Buy light bulbs', 'Call the plumber', 'Renew the home insurance', 'Kitchen:', 'Garden:', 'Garage:']);

	await page.getByRole('button', { name: 'Edit Call the plumber' }).click();
	await page.getByRole('button', { name: 'Rename' }).click();
	await page.getByRole('textbox', { name: 'Task title' }).fill('Call the plumber back');
	await page.keyboard.press('Enter');
	await serverHasTop(['Buy light bulbs', 'Call the plumber back', 'Renew the home insurance', 'Kitchen:', 'Garden:', 'Garage:']);

	// A task goes to its line on the list.
	await page.getByRole('list', { name: 'Top-level rows' }).getByRole('button', { name: 'Renew the home insurance', exact: true }).click();
	await expect(line(page, 'Renew the home insurance')).toBeInViewport();

	async function serverHasTop(expected: string[]) {
		await expect.poll(() => top(served), { timeout: 15_000 }).toEqual(expected);
	}
});

test('reversing sends every top-level row, the pinned ones first', async ({ page, app, build, served }) => {
	await withHouse(page, app, build, served);
	await page.getByRole('button', { name: 'More options' }).click();
	await page.getByRole('menuitem', { name: 'Reverse top-level order' }).click();
	await expect.poll(() => top(served), { timeout: 15_000 }).toEqual(['Garage:', 'Buy light bulbs', 'Garden:', '—', 'Kitchen:', 'Renew the home insurance', 'Call the plumber']);
	await expect(header(page, 'Garage')).toBeVisible();
	await page.getByRole('status').getByRole('button', { name: 'Undo' }).click();
	await serverHas(served, start);
});
