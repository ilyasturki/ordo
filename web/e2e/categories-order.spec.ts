import { expect, shoot, test } from './fixtures';
import { createProject, empty } from './ordo';

async function addCategory(page: import('@playwright/test').Page, name: string, first: boolean) {
	if (first) await page.getByRole('button', { name: 'New top-level note' }).click();
	else {
		await page.getByRole('button', { name: 'More options' }).click();
		await page.getByRole('menuitem', { name: 'New top-level note' }).click();
	}
	await page.getByRole('textbox', { name: 'New top-level note' }).fill(name);
	await page.keyboard.press('Enter');
}

const names = (page: import('@playwright/test').Page) => page.getByRole('button', { name: /, top-level note menu$/ });

/** A new note lands above the one in sight, so the last added reads first. */
test('reversing the categories is one step, and Undo puts them back', async ({ page, app }, info) => {
	await page.goto(app());
	await empty(page);
	await createProject(page, 'Garden');
	for (const [i, name] of ['Tools', 'Pots', 'Beds'].entries()) await addCategory(page, name, i === 0);
	await expect(names(page)).toHaveText(['Beds', 'Pots', 'Tools']);

	await page.getByRole('button', { name: 'More options' }).click();
	await page.getByRole('menuitem', { name: 'Reverse top-level order' }).click();
	await expect(names(page)).toHaveText(['Tools', 'Pots', 'Beds']);
	const snack = page.getByRole('status');
	await expect(snack).toContainText('Reversed the top-level order');
	await shoot(page, 'reversed', info.project.name);

	await snack.getByRole('button', { name: 'Undo' }).click();
	await expect(names(page)).toHaveText(['Beds', 'Pots', 'Tools']);

	await page.getByRole('button', { name: 'More options' }).click();
	await page.getByRole('menuitem', { name: 'Reverse top-level order' }).click();
	await expect(names(page)).toHaveText(['Tools', 'Pots', 'Beds']);
	await page.reload();
	await expect(names(page)).toHaveText(['Tools', 'Pots', 'Beds']);
});

test('a clash on a numbered name offers the shift, applied as one step', async ({ page, app }, info) => {
	await page.goto(app());
	await empty(page);
	await createProject(page, 'Sprints');
	for (const [i, name] of ['Sprint 3', 'Sprint 2', 'Sprint 1'].entries()) await addCategory(page, name, i === 0);

	await page.getByRole('button', { name: 'More options' }).click();
	await page.getByRole('menuitem', { name: 'New top-level note' }).click();
	await page.getByRole('textbox', { name: 'New top-level note' }).fill('Sprint 2');
	await page.keyboard.press('Enter');
	const dialog = page.getByRole('dialog', { name: '“Sprint 2” is taken' });
	const choices = dialog.getByRole('button');
	await expect(choices.first()).toHaveText(/^Shift up: Sprint 3 → Sprint 4, Sprint 2 → Sprint 3, then add Sprint 2$/);
	await expect(choices.nth(1)).toHaveText('Up to “Sprint 4”');
	await shoot(page, 'clash', info.project.name);

	await choices.first().click();
	await expect(names(page)).toHaveText(['Sprint 2', 'Sprint 1', 'Sprint 3', 'Sprint 4']);

	await page.getByRole('status').getByRole('button', { name: 'Undo' }).click();
	await expect(names(page)).toHaveText(['Sprint 1', 'Sprint 2', 'Sprint 3']);
});

test('renaming into a taken number can shift the others down', async ({ page, app }) => {
	await page.goto(app());
	await empty(page);
	await createProject(page, 'Sprints');
	for (const [i, name] of ['Sprint 4', 'Sprint 3', 'Sprint 2'].entries()) await addCategory(page, name, i === 0);

	await page.getByRole('button', { name: 'Sprint 4, top-level note menu' }).click();
	await page.getByRole('button', { name: 'Rename' }).click();
	await page.getByRole('textbox', { name: 'Top-level note name' }).fill('Sprint 3');
	await page.keyboard.press('Enter');
	const dialog = page.getByRole('dialog', { name: '“Sprint 3” is taken' });
	await dialog.getByRole('button', { name: /^Shift down: Sprint 2 → Sprint 1, Sprint 3 → Sprint 2, then Sprint 4 → Sprint 3$/ }).click();
	await expect(names(page)).toHaveText(['Sprint 1', 'Sprint 2', 'Sprint 3']);
	await page.getByRole('status').getByRole('button', { name: 'Undo' }).click();
	await expect(names(page)).toHaveText(['Sprint 2', 'Sprint 3', 'Sprint 4']);
});

test('the shift offers the core\'s full names, and one Undo takes the whole cascade back', async ({ page, app }) => {
	await page.goto(app());
	await empty(page);
	await createProject(page, 'Versions');
	for (const [i, name] of ['0.16.3', '0.16.2'].entries()) await addCategory(page, name, i === 0);

	await page.getByRole('button', { name: '0.16.2, top-level note menu' }).click();
	await page.getByRole('button', { name: 'Rename' }).click();
	await page.getByRole('textbox', { name: 'Top-level note name' }).fill('0.16.3');
	await page.keyboard.press('Enter');
	const dialog = page.getByRole('dialog', { name: '“0.16.3” is taken' });
	await expect(dialog.getByRole('button').first()).toHaveText('Shift up: 0.16.3 → 0.16.4, then 0.16.2 → 0.16.3');
	await dialog.getByRole('button').first().click();
	await expect(names(page)).toHaveText(['0.16.3', '0.16.4']);
	await page.getByRole('status').getByRole('button', { name: 'Undo' }).click();
	await expect(names(page)).toHaveText(['0.16.2', '0.16.3']);
});

test('moving the last number to the first offers the shift up through every name between', async ({ page, app }) => {
	await page.goto(app());
	await empty(page);
	await createProject(page, 'Numbers');
	for (const [i, name] of ['3', '2', '1'].entries()) await addCategory(page, name, i === 0);

	await page.getByRole('button', { name: '3, top-level note menu' }).click();
	await page.getByRole('button', { name: 'Rename' }).click();
	await page.getByRole('textbox', { name: 'Top-level note name' }).fill('1');
	await page.keyboard.press('Enter');
	const dialog = page.getByRole('dialog', { name: '“1” is taken' });
	const shift = dialog.getByRole('button', { name: /^Shift up/ });
	await expect(shift).toHaveText('Shift up: 2 → 3, 1 → 2, then 3 → 1');
	await shift.click();
	await expect(names(page)).toHaveText(['2', '3', '1']);
	await page.getByRole('status').getByRole('button', { name: 'Undo' }).click();
	await expect(names(page)).toHaveText(['1', '2', '3']);
});

test('a clash on a rename hides the sheet while it asks, and Cancel brings it back with the typed name', async ({ page, app }, info) => {
	await page.goto(app());
	await empty(page);
	await createProject(page, 'Clashes');
	for (const [i, name] of ['Pots', 'Beds'].entries()) await addCategory(page, name, i === 0);

	await page.getByRole('button', { name: 'Pots, top-level note menu' }).click();
	await page.getByRole('button', { name: 'Rename' }).click();
	await page.getByRole('textbox', { name: 'Top-level note name' }).fill('Beds');
	await page.keyboard.press('Enter');
	const dialog = page.getByRole('dialog', { name: '“Beds” is taken' });
	await expect(dialog).toBeVisible();
	await expect(page.getByRole('dialog', { name: 'Top-level note' })).toBeHidden();
	await shoot(page, 'clash-over-sheet', info.project.name);

	await dialog.getByRole('button', { name: 'Cancel' }).click();
	await expect(dialog).toBeHidden();
	await expect(page.getByRole('textbox', { name: 'Top-level note name' })).toHaveValue('Beds');

	await page.keyboard.press('Enter');
	await page.getByRole('dialog', { name: '“Beds” is taken' }).getByRole('button', { name: 'Name it “Beds (2)”' }).click();
	await expect(page.getByRole('dialog', { name: 'Top-level note' })).toBeHidden();
	await expect(names(page)).toHaveText(['Beds', 'Beds (2)']);
});
