import type { Page } from '@playwright/test';
import { expect, shoot, test } from './fixtures';
import { filter, header, list, row, section, titles, withDrag } from './drag';

async function addSeparator(page: Page, category: string, label: string) {
	await header(page, category).click();
	await page.getByRole('button', { name: 'Add separator inside' }).click();
	await page.getByRole('textbox', { name: 'Separator label' }).fill(label);
	await page.keyboard.press('Enter');
	await expect(page.getByRole('textbox', { name: 'Separator label' })).toBeHidden();
}

test('under a filter two separators added in a row both show, as real separators', async ({ page, app }, info) => {
	await withDrag(page, app());
	await filter(page, 'Todo');
	await addSeparator(page, 'Inbox', 'First');
	await addSeparator(page, 'Inbox', 'Second');
	await expect(page.getByRole('status').filter({ hasText: /Clear the filter/ })).toHaveCount(0);
	await expect.poll(() => titles(page, 'Inbox')).toEqual(['First', 'Second', 'Plan the trip', 'Done', 'Book the ferry', 'Pack the bags', 'Next', 'Call the bank', 'Renew passport']);
	await expect(row(page, 'Second'), 'its section is empty, yet it draws').toBeVisible();
	await expect(row(page, 'First')).toBeVisible();
	await expect(section(page, 'Done · 2 hidden')).toBeVisible();
	await expect(row(page, 'Second').getByRole('link', { name: 'Second' }), 'it opens as a separator does').toBeVisible();
	await shoot(page, 'separators-in-a-row', info.project.name);
});

test('a filter by section keeps the rows of the sections it lists, every separator drawn', async ({ page, app }, info) => {
	await withDrag(page, app());
	await page.getByRole('button', { name: 'Filter', exact: true }).click();
	const sheet = page.getByRole('dialog', { name: 'Filter' });
	await sheet.getByRole('button', { name: 'Inbox · Done', exact: true }).click();
	await expect(sheet.getByRole('button', { name: 'Inbox · Done', exact: true })).toHaveAttribute('aria-pressed', 'true');
	await shoot(page, 'section-filter-sheet', info.project.name);
	await page.keyboard.press('Escape');
	await expect(sheet).toBeHidden();

	await expect(row(page, 'Done')).toBeVisible();
	await expect(row(page, 'Book the ferry')).toBeVisible();
	await expect(row(page, 'Pack the bags')).toBeVisible();
	await expect(row(page, 'Plan the trip'), 'above the first separator, in no section').toHaveCount(0);
	await expect(section(page, 'Next · 2 hidden')).toBeVisible();
	await expect(section(page, 'Later · 2 hidden')).toBeVisible();
	await expect(row(page, 'Write the report')).toHaveCount(0);
	await shoot(page, 'section-filter', info.project.name);

	await page.reload();
	await expect(section(page, 'Next · 2 hidden'), 'kept in the view').toBeVisible();
	await expect(list(page).locator('[data-key^="t:"]').filter({ hasText: 'Plan the trip' })).toHaveCount(0);
});
