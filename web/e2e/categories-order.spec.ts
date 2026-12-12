import { expect, shoot, test } from './fixtures';
import { createProject, empty } from './ordo';

async function addCategory(page: import('@playwright/test').Page, name: string, first: boolean) {
	if (first) await page.getByRole('button', { name: 'New category' }).click();
	else {
		await page.getByRole('button', { name: 'More options' }).click();
		await page.getByRole('menuitem', { name: 'New category' }).click();
	}
	await page.getByRole('textbox', { name: 'New category' }).fill(name);
	await page.keyboard.press('Enter');
}

const names = (page: import('@playwright/test').Page) => page.getByRole('button', { name: /, category menu$/ });

test('reversing the categories is one step, and Undo puts them back', async ({ page, app }, info) => {
	await page.goto(app());
	await empty(page);
	await createProject(page, 'Garden');
	for (const [i, name] of ['Beds', 'Pots', 'Tools'].entries()) await addCategory(page, name, i === 0);
	await expect(names(page)).toHaveText(['Beds', 'Pots', 'Tools']);

	await page.getByRole('button', { name: 'More options' }).click();
	await page.getByRole('menuitem', { name: 'Reverse category order' }).click();
	await expect(names(page)).toHaveText(['Tools', 'Pots', 'Beds']);
	const snack = page.getByRole('status');
	await expect(snack).toContainText('Reversed the categories');
	await shoot(page, 'reversed', info.project.name);

	await snack.getByRole('button', { name: 'Undo' }).click();
	await expect(names(page)).toHaveText(['Beds', 'Pots', 'Tools']);

	await page.getByRole('button', { name: 'More options' }).click();
	await page.getByRole('menuitem', { name: 'Reverse category order' }).click();
	await expect(names(page)).toHaveText(['Tools', 'Pots', 'Beds']);
	await page.reload();
	await expect(names(page)).toHaveText(['Tools', 'Pots', 'Beds']);
});

test('a clash on a numbered name offers the shift, applied as one step', async ({ page, app }, info) => {
	await page.goto(app());
	await empty(page);
	await createProject(page, 'Sprints');
	for (const [i, name] of ['Sprint 1', 'Sprint 2', 'Sprint 3'].entries()) await addCategory(page, name, i === 0);

	await page.getByRole('button', { name: 'More options' }).click();
	await page.getByRole('menuitem', { name: 'New category' }).click();
	await page.getByRole('textbox', { name: 'New category' }).fill('Sprint 2');
	await page.keyboard.press('Enter');
	const dialog = page.getByRole('dialog', { name: '“Sprint 2” is taken' });
	const choices = dialog.getByRole('button');
	await expect(choices.first()).toHaveText(/^Shift up: 3 → 4, 2 → 3, then new → Sprint 2$/);
	await expect(choices.nth(1)).toHaveText('Up to “Sprint 4”');
	await shoot(page, 'clash', info.project.name);

	await choices.first().click();
	await expect(names(page)).toHaveText(['Sprint 1', 'Sprint 3', 'Sprint 4', 'Sprint 2']);

	await page.getByRole('status').getByRole('button', { name: 'Undo' }).click();
	await expect(names(page)).toHaveText(['Sprint 1', 'Sprint 2', 'Sprint 3']);
});

test('renaming into a taken number can shift the others down', async ({ page, app }) => {
	await page.goto(app());
	await empty(page);
	await createProject(page, 'Sprints');
	for (const [i, name] of ['Sprint 2', 'Sprint 3', 'Sprint 4'].entries()) await addCategory(page, name, i === 0);

	await page.getByRole('button', { name: 'Sprint 4, category menu' }).click();
	await page.getByRole('button', { name: 'Rename' }).click();
	await page.getByRole('textbox', { name: 'Category name' }).fill('Sprint 3');
	await page.keyboard.press('Enter');
	const dialog = page.getByRole('dialog', { name: '“Sprint 3” is taken' });
	await dialog.getByRole('button', { name: /^Shift down: 2 → 1, 3 → 2, then 4 → 3$/ }).click();
	await expect(names(page)).toHaveText(['Sprint 1', 'Sprint 2', 'Sprint 3']);
	await page.getByRole('status').getByRole('button', { name: 'Undo' }).click();
	await expect(names(page)).toHaveText(['Sprint 2', 'Sprint 3', 'Sprint 4']);
});
