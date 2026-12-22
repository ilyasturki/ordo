import type { Page } from '@playwright/test';
import { box, file, list, titles, withDrag } from './drag';
import { expect, shoot, test } from './fixtures';
import { pane, phone } from './ordo';

const grid = (page: Page) => page.getByRole('region', { name: 'Overview' });
const card = (page: Page, name: string) => grid(page).getByRole('region', { name });
const cardRow = (page: Page, title: string) => grid(page).getByRole('link', { name: new RegExp('^' + title) });

async function overview(page: Page) {
	await page.getByRole('button', { name: 'Overview', exact: true }).click();
	await expect(grid(page)).toBeVisible();
}

/** The mouse pressed on the row and carried over the card, as a person drags. */
async function carry(page: Page, title: string, onto: string) {
	const from = await box(cardRow(page, title));
	await card(page, onto).scrollIntoViewIfNeeded();
	const to = await box(card(page, onto));
	await page.mouse.move(from.x + 40, from.y + from.height / 2);
	await page.mouse.down();
	await page.mouse.move(from.x + 46, from.y + from.height / 2 + 6, { steps: 2 });
	await page.mouse.move(to.x + to.width / 2, to.y + to.height / 2, { steps: 15 });
	await page.mouse.up();
}

test('the overview shows a card per category holding rows, in columns that follow the width', async ({ page, app }, info) => {
	await withDrag(page, app());
	await overview(page);
	await expect(page).toHaveURL(/\?vue=grille$/);
	await expect(page.getByRole('heading', { level: 1 })).toHaveText('Drag');
	await expect(list(page)).toHaveCount(0);
	for (const name of ['Inbox', 'Work', 'Home', 'Shapes', 'Reading']) await expect(card(page, name)).toBeVisible();
	await expect(card(page, 'Empty'), 'a category with no rows has no card').toHaveCount(0);
	await expect(cardRow(page, 'Done'), 'a separator is not a row').toHaveCount(0);

	const lefts = await grid(page).getByRole('region').evaluateAll((els) => new Set(els.map((el) => Math.round(el.getBoundingClientRect().left))).size);
	expect(lefts).toBe(phone(info) ? 2 : 4);
	await shoot(page, 'overview', info.project.name);

	await page.reload();
	await expect(grid(page)).toBeVisible();
	await page.goBack();
	await expect(list(page)).toBeVisible();
	await page.goForward();
	await expect(grid(page)).toBeVisible();
});

test('a card stops at eight rows and says how many more, and its header and +n return to the list there', async ({ page, app }) => {
	await withDrag(page, app());
	await overview(page);
	const reading = card(page, 'Reading');
	await expect(reading.getByRole('link')).toHaveCount(8);
	await expect(reading.getByRole('button', { name: '+4' })).toBeVisible();
	await reading.getByRole('button', { name: '+4' }).click();
	await expect(page).not.toHaveURL(/vue=/);
	await expect(page.getByRole('button', { name: 'Reading, top-level note menu' })).toBeInViewport();

	await overview(page);
	await card(page, 'Work').getByRole('button', { name: 'Work, show in the list' }).click();
	await expect(list(page)).toBeVisible();
	await expect(page.getByRole('button', { name: 'Work, top-level note menu' })).toBeInViewport();
});

test('a row opens the side panel, the overview stays in the address, and closing returns to it', async ({ page, app }, info) => {
	await withDrag(page, app());
	await overview(page);
	await cardRow(page, 'Fix the sink').click();
	await expect(page).toHaveURL(/\/t\/[^?]+\?vue=grille$/);
	await expect(pane(page)).toBeVisible();
	if (!phone(info)) await expect(grid(page)).toBeVisible();
	await shoot(page, 'overview-panel', info.project.name);
	if (phone(info)) await pane(page).getByRole('button', { name: 'Back' }).click();
	else await page.keyboard.press('Escape');
	await expect(page).toHaveURL(/\/p\/[^/]+\?vue=grille$/);
	await expect(grid(page)).toBeVisible();
});

test('a row dragged onto another card goes to the end of its group with its children, and one undo takes it back', async ({ page, app }) => {
	await withDrag(page, app());
	await overview(page);
	await carry(page, 'Renew passport', 'Work');
	await expect.poll(() => titles(page, 'Work')).toEqual(['Write the report', 'Review the slides', 'Later', 'Old ticket', 'Older ticket', 'Renew passport']);
	await expect(card(page, 'Work').getByRole('link', { name: /^Renew passport/ })).toBeVisible();
	await expect(card(page, 'Inbox').getByRole('link', { name: /^Renew passport/ })).toHaveCount(0);

	await page.keyboard.press('u');
	await expect.poll(async () => (await file(page)).categories.find((c) => c.name === 'Inbox')!.tasks.map((t) => t.title).at(-1)).toBe('Renew passport');
	await expect.poll(() => titles(page, 'Work')).toEqual(['Write the report', 'Review the slides', 'Later', 'Old ticket', 'Older ticket']);

	await carry(page, 'Paint the door', 'Inbox');
	await expect
		.poll(async () => (await file(page)).categories.find((c) => c.name === 'Inbox')!.tasks.slice(-3).map((t) => [t.title, !!t.parent_id]))
		.toEqual([['Paint the door', false], ['Buy the paint', true], ['Sand the door', true]]);
	await expect.poll(() => titles(page, 'Home')).toEqual(['Fix the sink', 'Mow the lawn', 'Clean the gutter']);
});

test('B opens and closes the overview, and H and L carry the row to the card before or after', async ({ page, app }, info) => {
	await withDrag(page, app());
	await page.keyboard.press('B');
	await expect(grid(page)).toBeVisible();
	await expect(page).toHaveURL(/\?vue=grille$/);

	await cardRow(page, 'Renew passport').click();
	await expect(pane(page)).toBeVisible();
	if (phone(info)) await pane(page).getByRole('button', { name: 'Back' }).click();
	else await page.keyboard.press('Escape');
	await expect(grid(page)).toBeVisible();

	await page.keyboard.press('L');
	await expect.poll(() => titles(page, 'Work')).toEqual(['Write the report', 'Review the slides', 'Later', 'Old ticket', 'Older ticket', 'Renew passport']);
	await page.keyboard.press('H');
	await expect.poll(() => titles(page, 'Inbox')).toEqual(['Plan the trip', 'Done', 'Book the ferry', 'Pack the bags', 'Next', 'Call the bank', 'Renew passport']);
	await expect.poll(() => titles(page, 'Work')).toEqual(['Write the report', 'Review the slides', 'Later', 'Old ticket', 'Older ticket']);

	await page.keyboard.press('B');
	await expect(list(page)).toBeVisible();
	await expect(page).not.toHaveURL(/vue=/);
});
