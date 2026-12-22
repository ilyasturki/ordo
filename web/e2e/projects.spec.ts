import { readFileSync } from 'node:fs';
import { expect, shoot, test } from './fixtures';
import { empty, ferry, phone, stored, withFerry } from './ordo';

test('a project is created, renamed, grouped and deleted in the browser', async ({ page, app }, info) => {
	await page.goto(app());
	await empty(page);
	await shoot(page, 'empty', info.project.name);

	await page.getByRole('button', { name: 'New project' }).click();
	await page.getByRole('textbox', { name: 'New project' }).fill('Garden');
	await page.keyboard.press('Enter');
	await expect(page).toHaveURL(new RegExp(`${app('/p')}/[0-9a-f-]+$`));
	await expect(page.getByText('No top-level notes yet')).toBeVisible();

	await page.getByRole('button', { name: 'New top-level note' }).click();
	await page.getByRole('textbox', { name: 'New top-level note' }).fill('Beds');
	await page.keyboard.press('Enter');
	await expect(page.getByRole('button', { name: 'Beds, top-level note menu' })).toBeVisible();

	await page.getByRole('navigation', { name: 'Projects' }).filter({ visible: true }).getByRole('link', { name: 'Garden' }).click();
	await expect(page.getByRole('dialog').getByRole('heading', { name: 'Garden' })).toBeVisible();
	await expect(page.getByRole('textbox', { name: 'Project name' })).toHaveCount(0);
	await page.getByRole('button', { name: 'Rename' }).click();
	const name = page.getByRole('textbox', { name: 'Project name' });
	await name.fill('Allotment');
	// Esc keeps a name, as Enter does.
	await page.keyboard.press('Escape');
	await expect(page.getByRole('navigation', { name: 'Projects' }).getByRole('link', { name: 'Allotment' }).first()).toBeAttached();

	await page.getByRole('navigation', { name: 'Projects' }).filter({ visible: true }).getByRole('link', { name: 'Allotment' }).first().click();
	await page.getByRole('button', { name: 'Group' }).click();
	await page.getByRole('textbox', { name: 'Group' }).fill('Home');
	await page.keyboard.press('Enter');
	await expect(page.getByRole('status')).toHaveCount(0);

	await page.getByRole('button', { name: 'More options' }).click();
	await page.getByRole('menuitem', { name: 'New top-level note' }).click();
	await page.getByRole('textbox', { name: 'New top-level note' }).fill('beds');
	await page.keyboard.press('Enter');
	await expect(page.getByRole('dialog', { name: '“Beds” is taken' })).toBeVisible();
	await page.getByRole('button', { name: 'Name it “beds (2)”' }).click();
	await expect(page.getByRole('button', { name: 'beds (2), top-level note menu' })).toBeVisible();

	await page.reload();
	await expect(page.getByRole('button', { name: 'beds (2), top-level note menu' })).toBeVisible();
	if (!phone(info)) await expect(page.getByRole('button', { name: 'Workspace: Home' })).toBeVisible();
	await shoot(page, 'project', info.project.name);

	await page.getByRole('button', { name: 'More options' }).click();
	await page.getByRole('menuitem', { name: 'Delete project' }).click();
	const confirm = page.getByRole('dialog', { name: 'Delete project “Allotment”?' });
	await expect(confirm).toContainText('Its 2 top-level notes go too.');
	await confirm.getByRole('button', { name: 'Delete' }).click();
	await expect(page.getByRole('heading', { name: 'No projects yet' })).toBeVisible();
	await expect(page).toHaveURL(app());
});

test('a taken name ending in a number offers the next free number up and down', async ({ page, app }) => {
	await page.goto(app());
	await page.getByRole('button', { name: 'New project' }).click();
	await page.getByRole('textbox', { name: 'New project' }).fill('Sprints');
	await page.keyboard.press('Enter');
	await page.getByRole('button', { name: 'New top-level note' }).click();
	await page.getByRole('textbox', { name: 'New top-level note' }).fill('Sprint 3');
	await page.keyboard.press('Enter');
	for (const name of ['Sprint 4', 'Sprint 4']) {
		await page.getByRole('button', { name: 'More options' }).click();
		await page.getByRole('menuitem', { name: 'New top-level note' }).click();
		await page.getByRole('textbox', { name: 'New top-level note' }).fill(name);
		await page.keyboard.press('Enter');
	}
	const dialog = page.getByRole('dialog', { name: '“Sprint 4” is taken' });
	await expect(dialog.getByRole('button', { name: 'Down to “Sprint 2”' })).toBeVisible();
	await dialog.getByRole('button', { name: 'Up to “Sprint 5”' }).click();
	await expect(page.getByRole('button', { name: 'Sprint 5, top-level note menu' })).toBeVisible();
});

test('projects switch from the tabs on a phone and the side list on a wide screen', async ({ page, app }, info) => {
	await withFerry(page, app());
	const nav = page.getByRole('navigation', { name: 'Projects' }).filter({ visible: true });
	await nav.getByRole('button', { name: 'New project' }).click();
	await page.getByRole('textbox', { name: 'New project' }).fill('Homelab');
	await page.keyboard.press('Enter');
	await expect(page.getByText('No top-level notes yet')).toBeVisible();
	await expect(nav.getByRole('link', { name: 'Homelab' })).toHaveAttribute('aria-current', 'page');

	await nav.getByRole('link', { name: 'ferry' }).click();
	await expect(page.getByRole('list', { name: 'ferry' })).toBeVisible();
	await expect(nav.getByRole('link', { name: 'ferry' })).toHaveAttribute('aria-current', 'page');

	// A reload opens on the project last shown.
	const id = JSON.parse(readFileSync(ferry, 'utf8')).id;
	await expect.poll(() => stored(page, 'current')).toBe(id);
	await page.goto(app());
	await expect(page.getByRole('list', { name: 'ferry' })).toBeVisible();

	// A tap on the open project opens its sheet, on its name with a Rename row.
	await nav.getByRole('link', { name: 'ferry' }).click();
	await expect(page.getByRole('dialog').getByRole('heading', { name: 'ferry' })).toBeVisible();
	await page.keyboard.press('Escape');
});

test('a project file imports, and exports as ordo writes it', async ({ page, app }) => {
	await withFerry(page, app());
	await expect(page.getByRole('status')).toHaveCount(0);

	await page.getByRole('button', { name: 'More options' }).click();
	const download = page.waitForEvent('download');
	await page.getByRole('menuitem', { name: 'Export project' }).click();
	const file = await download;
	const id = JSON.parse(readFileSync(ferry, 'utf8')).id;
	expect(file.suggestedFilename()).toBe(`${id}.json`);
	const exported = JSON.parse(readFileSync(await file.path(), 'utf8'));
	expect(exported.schema).toBeGreaterThan(0);
	expect(exported.name).toBe('ferry');

	// The same file again is refused: its name is taken.
	await page.getByRole('button', { name: 'More options' }).click();
	const chooser = page.waitForEvent('filechooser');
	await page.getByRole('menuitem', { name: 'Import a project' }).click();
	await (await chooser).setFiles(ferry);
	await expect(page.getByRole('status')).toHaveText(/Can't import ferry\.json: A project with that name already exists/);
});

test('a link to a project this browser lacks lands on the app', async ({ page, app }) => {
	await page.goto(app('/p/nowhere'));
	await empty(page);
	await expect(page).toHaveURL(app());
});

