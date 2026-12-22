import type { Page } from '@playwright/test';
import { expect, shoot, test } from './fixtures';
import { empty } from './ordo';

const fixture = new URL('./loose.json', import.meta.url).pathname;
const list = (page: Page) => page.getByRole('list', { name: 'TEST loose' });
const line = (page: Page, title: string) => list(page).locator('[data-key^="t:"]').filter({ hasText: title });

async function withLoose(page: Page, url: string) {
	await page.goto(url);
	await empty(page);
	const chooser = page.waitForEvent('filechooser');
	await page.getByRole('button', { name: 'Import a project' }).click();
	await (await chooser).setFiles(fixture);
	await expect(list(page)).toBeVisible({ timeout: 20_000 });
}

test('a loose run after a note reads as its own group, apart from the note above', async ({ page, app }, info) => {
	await withLoose(page, app());
	await expect(list(page).getByRole('button', { name: 'TEST Group, top-level note menu' })).toBeVisible();
	await expect(list(page).getByRole('heading')).toHaveCount(1);

	const inside = (await line(page, 'TEST inside group').boundingBox())!;
	const after = (await line(page, 'TEST loose after group').boundingBox())!;
	const gap = after.y - (inside.y + inside.height);
	expect(gap, 'a gap, as between two groups').toBeGreaterThanOrEqual(12);

	await shoot(page, 'loose-list', info.project.name);
});

test('the overview titles the loose card the way the phone does', async ({ page, app }) => {
	await withLoose(page, app());
	await page.getByRole('button', { name: 'Overview', exact: true }).click();
	const grid = page.getByRole('region', { name: 'Overview' });
	await expect(grid.getByRole('region', { name: 'Top-level tasks' })).toHaveCount(2);
	await expect(grid.getByRole('region', { name: 'TEST Group' })).toBeVisible();
});
