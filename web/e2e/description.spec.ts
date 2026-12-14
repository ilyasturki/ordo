import { expect, shoot, test } from './fixtures';
import { editor, openDescription, pane, phone, reading, row, taskLink, withFerry, writeDescription } from './ordo';

const notes = '# Plan\n- [x] write it\n- [ ] ship **soon** with `just release`\nSee https://example.com/ordo and ~~drop~~ this';

test('Enter continues a list and a checkbox, and an empty item ends the list', async ({ page, app }) => {
	await withFerry(page, app());
	await taskLink(page, 'Dry-run flag').click();
	const field = await openDescription(page);
	await field.pressSequentially('- [ ] one');
	await field.press('Enter');
	await expect(field).toHaveValue('- [ ] one\n- [ ] ');
	await field.pressSequentially('two');
	await field.press('Enter');
	await field.press('Enter');
	await expect(field).toHaveValue('- [ ] one\n- [ ] two\n');
	await field.pressSequentially('1. a');
	await field.press('Enter');
	await expect(field).toHaveValue('- [ ] one\n- [ ] two\n1. a\n2. ');
});

test('shortcuts wrap the word under the caret, Tab indents a list item and ctrl+z takes it back', async ({ page, app }) => {
	await withFerry(page, app());
	await taskLink(page, 'Dry-run flag').click();
	const field = await openDescription(page);
	await field.fill('hello');
	await field.press('ControlOrMeta+b');
	await expect(field).toHaveValue('**hello**');
	await field.press('ControlOrMeta+b');
	await expect(field).toHaveValue('hello');
	await field.press('ControlOrMeta+e');
	await expect(field).toHaveValue('`hello`');
	await field.fill('- item');
	await field.press('Tab');
	await expect(field).toHaveValue('  - item');
	await field.press('Shift+Tab');
	await expect(field).toHaveValue('- item');
	await field.press('Alt+x');
	await expect(field).toHaveValue('- [ ] item');
	await field.press('ControlOrMeta+z');
	await expect(field).toHaveValue('- item');
	await field.fill('see docs');
	await field.press('Home');
	await field.press('Shift+End');
	await field.press('ControlOrMeta+k');
	await expect(field).toHaveValue('[see docs]()');
});

test('typing a bracket closes it, and typing the closer steps over it', async ({ page, app }) => {
	await withFerry(page, app());
	await taskLink(page, 'Dry-run flag').click();
	const field = await openDescription(page);
	await field.pressSequentially('a (b');
	await expect(field).toHaveValue('a (b)');
	await field.press(')');
	await expect(field).toHaveValue('a (b)');
	await field.press('Backspace');
	await expect(field).toHaveValue('a (b');
});

test('the highlight sits exactly under the text it colours', async ({ page, app }, info) => {
	await withFerry(page, app());
	await taskLink(page, 'Dry-run flag').click();
	const field = await openDescription(page);
	await field.fill(notes + '\n\n```\ncode line that is long enough to wrap around on a phone screen, surely\n```');
	const box = await field.boundingBox();
	const under = await pane(page).locator('pre[aria-hidden="true"]').boundingBox();
	expect(under!.height).toBeCloseTo(box!.height, 0);
	expect(under!.width).toBeCloseTo(box!.width, 0);
	const dimmed = pane(page).locator('pre[aria-hidden="true"] .opacity-60');
	await expect(dimmed.first()).toBeVisible();
	await expect(pane(page).locator('pre[aria-hidden="true"] .line-through')).toContainText('drop');
	await shoot(page, 'description-editing', info.project.name);
});

test('a description reads rendered on the task page and in the list, with its checklist progress', async ({ page, app }, info) => {
	await withFerry(page, app());
	await taskLink(page, 'Dry-run flag').click();
	await writeDescription(page, notes);
	const read = reading(page);
	await expect(editor(page)).toBeHidden();
	await expect(read).toContainText('☑ write it');
	await expect(read).toContainText('☐ ship soon with just release');
	await expect(read).not.toContainText('**');
	await expect(read).not.toContainText('~~');
	await expect(read.locator('.line-through')).toHaveText('drop');
	await expect(read).not.toContainText('`');
	await expect(read.locator('strong').filter({ hasText: 'soon' })).toBeVisible();
	await expect(read.locator('code').filter({ hasText: 'just release' })).toBeVisible();
	await expect(read.getByRole('link', { name: 'https://example.com/ordo' })).toHaveAttribute('href', 'https://example.com/ordo');
	await expect(pane(page).getByText('1/2', { exact: true })).toBeVisible();
	await shoot(page, 'description-reading', info.project.name);

	await read.click({ position: { x: 4, y: 4 } });
	await expect(editor(page)).toBeFocused();
	await expect(editor(page)).toHaveValue(notes);
	await editor(page).press('Escape');
	await expect(reading(page)).toBeVisible();

	if (phone(info)) await pane(page).getByRole('button', { name: 'Back' }).click();
	const listed = row(page, 'Dry-run flag');
	await expect(listed).toContainText('Plan');
	await expect(listed).not.toContainText('# ');
	await expect(listed).not.toContainText('`');
	await expect(listed).toContainText('1/2');
	await shoot(page, 'description-list', info.project.name);
});

test('the empty description is a quiet line, smaller than the text it will hold', async ({ page, app }) => {
	await withFerry(page, app());
	await taskLink(page, 'Dry-run flag').click();
	const add = pane(page).getByRole('button', { name: 'Add a description' });
	await expect(add).toBeVisible();
	const size = (el: typeof add) => el.evaluate((n) => parseFloat(getComputedStyle(n).fontSize));
	const typed = await (async () => {
		const field = await openDescription(page);
		const px = await size(field);
		await field.blur();
		return px;
	})();
	expect(await size(add)).toBeLessThan(typed);
});
