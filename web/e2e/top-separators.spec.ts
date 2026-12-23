import type { Page } from '@playwright/test';
import { box } from './drag';
import { expect, shoot, test } from './fixtures';
import { header, line, list, serverHas, start, top, withHouse } from './house';
import { pane } from './ordo';

test.use({ signedIn: false });
// Signing in starts the page again, which drops whatever it was still loading.
test.beforeEach(({ noise }) => noise(/NS_BINDING_ABORTED|net::ERR_ABORTED|cancelled/));

async function label(page: Page, text: string) {
	const field = page.getByRole('textbox', { name: 'Separator label' });
	await field.fill(text);
	await page.keyboard.press('Enter');
	await expect(field).toBeHidden();
}

async function addAbove(page: Page, note: string, text: string) {
	await header(page, note).click();
	await page.getByRole('button', { name: 'Add separator above' }).click();
	await label(page, text);
}

test('a note’s menu puts a separator above it, with room around it', async ({ page, app, build, served }, info) => {
	await withHouse(page, app, build, served);
	await addAbove(page, 'Garage', 'TEST errands');
	await serverHas(served, start.toSpliced(12, 0, '—TEST errands'));

	const gap = async (over: ReturnType<typeof line>, under: ReturnType<typeof line>) => {
		const a = await box(over);
		const b = await box(under);
		return b.y - (a.y + a.height);
	};
	const added = line(page, 'TEST errands').getByRole('link');
	expect(await gap(line(page, 'Buy light bulbs').getByRole('link'), added), 'above').toBeGreaterThanOrEqual(16);
	expect(await gap(added, header(page, 'Garage')), 'below').toBeGreaterThanOrEqual(8);
	await shoot(page, 'separator-above', info.project.name);

	// It isn't a task in the overview.
	await page.getByRole('button', { name: 'Overview', exact: true }).click();
	const grid = page.getByRole('region', { name: 'Overview' });
	await expect(grid.getByRole('region', { name: 'Garage' })).toBeVisible();
	await expect(grid.getByText('TEST errands')).toHaveCount(0);
});

test('above the first note after a pinned one, and above a pinned one', async ({ page, app, build, served }) => {
	await withHouse(page, app, build, served);
	await header(page, 'Garage').click();
	await page.getByRole('button', { name: 'Pin', exact: true }).click();
	await expect.poll(async () => (await top(served))[0], { timeout: 15_000 }).toBe('Garage:');
	await addAbove(page, 'Garage', 'TEST pinned');
	await expect.poll(async () => (await top(served)).slice(0, 3), { timeout: 15_000 }).toEqual(['—TEST pinned', 'Garage:', 'Call the plumber']);
	await addAbove(page, 'Kitchen', '');
	await expect.poll(async () => (await top(served)).slice(3, 6), { timeout: 15_000 }).toEqual(['Renew the home insurance', '—', 'Kitchen:']);
});

test('_ on a note’s title adds one above it, which is then renamed and deleted like any row', async ({ page, app, build, served }) => {
	await withHouse(page, app, build, served);
	const garden = list(page).locator('[data-key="c:garden"]');
	for (let i = 0; i < 9; i++) await page.keyboard.press('j');
	await expect(garden).toHaveClass(/bg-secondary-container/);
	await page.keyboard.press('Shift+Minus');
	await label(page, 'TEST outside');
	await serverHas(served, start.toSpliced(8, 0, '—TEST outside'));

	await line(page, 'TEST outside').getByRole('link').click();
	const title = pane(page).getByRole('textbox', { name: 'Title' });
	await title.fill('TEST yard');
	await title.press('Enter');
	await serverHas(served, start.toSpliced(8, 0, '—TEST yard'));
	await pane(page).getByRole('button', { name: 'More' }).click();
	await page.getByRole('menuitem', { name: 'Delete' }).click();
	await expect(pane(page)).toBeHidden();
	await serverHas(served, start);
});

test('a category filter hides the top level, so it says to clear it', async ({ page, app, build, served }) => {
	await withHouse(page, app, build, served);
	await page.getByRole('button', { name: 'Filter', exact: true }).click();
	await page.getByRole('dialog', { name: 'Filter' }).getByRole('button', { name: 'Kitchen', exact: true }).click();
	await page.keyboard.press('Escape');
	await header(page, 'Kitchen').click();
	await page.getByRole('button', { name: 'Add separator above' }).click();
	await expect(page.getByRole('status')).toContainText('Clear the filter to add a separator here');
	await expect(page.getByRole('textbox', { name: 'Separator label' })).toBeHidden();
	await expect(list(page)).toBeVisible();
	await serverHas(served, start);
});
