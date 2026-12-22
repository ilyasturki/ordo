import { expect, shoot, test } from './fixtures';
import { createProject, empty, phone, row, withFerry } from './ordo';

test('the project menu fits a phone and carries no row the sheet has', async ({ page, app }, info) => {
	await withFerry(page, app());
	await page.getByRole('button', { name: 'More options' }).click();
	const menu = page.getByRole('menu');
	await expect(menu.getByRole('menuitem', { name: 'Rename project' })).toHaveCount(0);
	await expect(menu.getByRole('menuitem', { name: 'Group' })).toHaveCount(0);
	const items = menu.getByRole('menuitem');
	await expect(items.last()).toBeInViewport({ ratio: 0.99 });
	await expect(items.first()).toBeInViewport({ ratio: 0.99 });
	const box = (await menu.boundingBox())!;
	expect(box.y + box.height).toBeLessThanOrEqual(page.viewportSize()!.height + 1);
	await shoot(page, 'menu', info.project.name);
});

test('the task pane shows only with a task open, and the list stays a readable width', async ({ page, app }, info) => {
	test.skip(phone(info), 'the wide screen’s');
	await withFerry(page, app());
	await expect(page.getByRole('article', { name: 'Task' })).toHaveCount(0);
	const list = (await page.getByRole('region', { name: 'Tasks' }).boundingBox())!;
	expect(list.width).toBeLessThanOrEqual(768 + 1);
	await shoot(page, 'no-task', info.project.name);

	await page.getByRole('list', { name: 'ferry' }).getByRole('link', { name: /^Per-host overrides/ }).click();
	await expect(page.getByRole('article', { name: 'Task' })).toBeVisible();
	const withTask = (await page.getByRole('region', { name: 'Tasks' }).boundingBox())!;
	expect(withTask.width).toBeGreaterThan(400);
});

test('the + sits below the last row, never over it', async ({ page, app }) => {
	await withFerry(page, app());
	const scroller = page.getByRole('region', { name: 'Tasks' });
	await scroller.evaluate((el) => el.scrollTo(0, 10_000));
	await page.evaluate(() => scrollTo(0, 10_000));
	const add = page.getByRole('button', { name: 'Add a task' });
	await expect(add).toBeInViewport();
	const rows = page.getByRole('list', { name: 'ferry' }).locator('[data-key^="t:"]');
	const last = rows.last();
	await expect(last).toBeInViewport();
	const a = (await add.boundingBox())!;
	const b = (await last.boundingBox())!;
	expect(b.y + b.height).toBeLessThanOrEqual(a.y + 1);
});

test('an empty project names itself in the bar', async ({ page, app }) => {
	await page.goto(app());
	await empty(page);
	await createProject(page, 'Garden');
	await expect(page.getByText('No top-level notes yet')).toBeVisible();
	await expect(page.getByRole('heading', { level: 1 })).toHaveText('Garden');
});

test('the screen shows what a quiet change did, so no snackbar says it again', async ({ page, app }) => {
	await page.goto(app());
	await empty(page);
	await createProject(page, 'Garden');
	await page.getByRole('navigation', { name: 'Projects' }).filter({ visible: true }).getByRole('link', { name: 'Garden' }).click();
	await page.getByRole('button', { name: 'Rename' }).click();
	await page.getByRole('textbox', { name: 'Project name' }).fill('Allotment');
	await page.keyboard.press('Enter');
	await expect(page.getByRole('heading', { level: 1 })).toHaveText('Allotment');
	await expect(page.getByRole('status')).toHaveCount(0);
});

test('a snackbar with an Undo goes away on its own after about four seconds', async ({ page, app }) => {
	await withFerry(page, app());
	await page.getByRole('button', { name: 'More options' }).click();
	await page.getByRole('menuitem', { name: 'Reverse top-level order' }).click();
	const snack = page.getByRole('status');
	await expect(snack).toContainText('Reversed the top-level order');
	const shown = Date.now();
	await expect(snack).toBeHidden({ timeout: 6_000 });
	expect(Date.now() - shown).toBeLessThan(5_500);
	expect(Date.now() - shown).toBeGreaterThan(3_000);
});

test('the filter switch says whether the filter is on', async ({ page, app }, info) => {
	await withFerry(page, app());
	await page.getByRole('button', { name: 'Filter', exact: true }).click();
	const sheet = page.getByRole('dialog', { name: 'Filter' });
	const state = sheet.getByRole('switch', { name: 'Filter on' }).locator('xpath=preceding-sibling::span');
	await expect(state).toHaveText('Off');
	await sheet.getByRole('button', { name: 'Todo' }).first().click();
	await expect(state).toHaveText('On');
	await shoot(page, 'filter-on', info.project.name);
	await sheet.getByRole('switch', { name: 'Filter on' }).click();
	await expect(state).toHaveText('Off');
});

test('the category and project sheets open on the plain name with a Rename row', async ({ page, app }) => {
	await withFerry(page, app());
	await page.getByRole('button', { name: 'v1.3.0, top-level note menu' }).click();
	const sheet = page.getByRole('dialog');
	await expect(sheet.getByRole('heading', { name: 'v1.3.0' })).toBeVisible();
	await expect(sheet.getByRole('textbox')).toHaveCount(0);
	await sheet.getByRole('button', { name: 'Rename' }).click();
	const field = sheet.getByRole('textbox', { name: 'Top-level note name' });
	await expect(field).toBeFocused();
	await expect(field).toHaveValue('v1.3.0');
	expect(await field.evaluate((el: HTMLInputElement) => [el.selectionStart, el.selectionEnd])).toEqual([0, 6]);
});

test('the disabled Pair button says what it waits for', async ({ page, app, build }) => {
	test.skip(build !== 'site', 'the private build signs in on its own server');
	await page.goto(app('/signin'));
	const pair = page.getByRole('button', { name: 'Pair', exact: true });
	await expect(pair).toBeDisabled();
	await expect(pair).toHaveAccessibleDescription(/pairing link/);
	await expect(page.getByText('Paste the pairing link or code above to pair.')).toBeVisible();
	await page.getByLabel('Pairing link or code').fill('https://x.test/pair/abc');
	await expect(pair).toBeEnabled();
	await expect(page.getByText('Paste the pairing link or code above to pair.')).toHaveCount(0);
});

test('between a phone and a full desktop the projects sit behind the bar’s button', async ({ page, app }, info) => {
	test.skip(phone(info), 'sets its own widths');
	await withFerry(page, app());
	await page.setViewportSize({ width: 1000, height: 800 });
	await expect(page.getByRole('navigation', { name: 'Projects' })).toBeHidden();
	await expect(page.getByRole('region', { name: 'Tasks' })).toBeVisible();
	await page.getByRole('list', { name: 'ferry' }).getByRole('link', { name: /^Per-host overrides/ }).click();
	await expect(page.getByRole('article', { name: 'Task' })).toBeVisible();
	await expect.poll(async () => (await page.getByRole('region', { name: 'Tasks' }).boundingBox())!.width).toBeLessThan(520);
	const list = (await page.getByRole('region', { name: 'Tasks' }).boundingBox())!;
	const task = (await page.getByRole('article', { name: 'Task' }).boundingBox())!;
	expect(list.x + list.width).toBeLessThanOrEqual(task.x + 1);
	expect(list.x).toBeLessThan(10);
	await expect(row(page, 'Per-host overrides')).toBeVisible();
});
