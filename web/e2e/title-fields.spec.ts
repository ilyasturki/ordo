import type { Locator } from '@playwright/test';
import { expect, shoot, test } from './fixtures';
import { pane, taskLink, withFerry } from './ordo';

const sentence = 'Rotate the signing keys on every machine that still holds the old ones. ';
const long = sentence.repeat(5).slice(0, 300).trim();

const size = (field: Locator) =>
	field.evaluate((el: HTMLTextAreaElement) => {
		const s = getComputedStyle(el);
		return {
			lines: (el.clientHeight - parseFloat(s.paddingTop) - parseFloat(s.paddingBottom)) / parseFloat(s.lineHeight),
			sideways: el.scrollWidth - el.clientWidth,
			below: el.scrollHeight - el.clientHeight
		};
	});

/** A title field wraps, grows to five lines and then scrolls, and holds no newline. */
async function behaves(field: Locator): Promise<void> {
	await field.fill('Short');
	expect((await size(field)).lines).toBeCloseTo(1, 0);
	await field.fill(long);
	await expect.poll(async () => (await size(field)).lines).toBeGreaterThan(1.5);
	expect((await size(field)).sideways).toBe(0);
	await field.fill(long.repeat(3));
	await expect.poll(async () => (await size(field)).lines).toBeCloseTo(5, 0);
	expect((await size(field)).below).toBeGreaterThan(0);
	await field.fill('Two\nlines');
	await expect(field).toHaveValue('Two lines');
	// An Enter that ends an IME composition is the composition's.
	await field.fill('Composing');
	await field.dispatchEvent('keydown', { key: 'Enter', isComposing: true });
	await expect(field).toHaveValue('Composing');
}

test('the add sheet’s title grows and Enter saves it', async ({ page, app }, info) => {
	await withFerry(page, app());
	await page.getByRole('button', { name: 'Add a task' }).click();
	const field = page.getByRole('dialog', { name: 'New task' }).getByRole('textbox', { name: 'New task' });
	await behaves(field);
	await field.fill(long);
	await shoot(page, 'title-add', info.project.name);
	await field.press('Enter');
	await expect(field).toHaveValue('');
	await expect.poll(async () => (await size(field)).lines).toBeCloseTo(1, 0);
	await field.fill('Shifted');
	await field.press('Shift+Enter');
	await expect(field).toHaveValue('');
	await page.keyboard.press('Escape');
	await expect(taskLink(page, long)).toBeVisible();
	await expect(taskLink(page, 'Shifted')).toBeVisible();
});

test('a name sheet’s field grows and Enter submits it', async ({ page, app }, info) => {
	await withFerry(page, app());
	await page.getByRole('button', { name: 'More options' }).click();
	await page.getByRole('menuitem', { name: 'New top-level note' }).click();
	const field = page.getByRole('textbox', { name: 'New top-level note' });
	await behaves(field);
	await field.fill(long);
	await shoot(page, 'title-name', info.project.name);
	await field.press('Enter');
	await expect(field).toBeHidden();
	await expect(page.getByRole('button', { name: `${long}, top-level note menu` })).toBeAttached();
});

test('the task page’s one-line fields grow and Enter submits them', async ({ page, app }, info) => {
	await withFerry(page, app());
	await taskLink(page, 'Dry-run flag').click();
	for (const [name, list] of [
		['Add a subtask', 'Subtasks'],
		['Add a note', 'Subtasks']
	] as const) {
		const field = pane(page).getByRole('textbox', { name });
		await behaves(field);
		await field.fill(`${name}: ${long}`);
		await shoot(page, `title-${name.split(' ').pop()}`, info.project.name);
		await field.press('Enter');
		await expect(field).toHaveValue('');
		await expect(pane(page).getByRole('list', { name: list }).getByRole('link', { name: `${name}: ${long}` })).toBeVisible();
	}

	const title = pane(page).getByRole('textbox', { name: 'Title' });
	for (const key of ['Enter', 'Shift+Enter']) {
		await title.click();
		await title.evaluate((el: HTMLTextAreaElement) => el.setSelectionRange(3, 3));
		await title.press(key);
		await expect(title).not.toBeFocused();
		await expect(title).toHaveValue('Dry-run flag for apply');
	}
});
