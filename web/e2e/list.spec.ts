import type { Project } from '../src/lib/core/types';
import { readProject } from '../src/lib/model/project';
import { Api } from '../src/lib/sync/api';
import { expect, shoot, test } from './fixtures';
import { pane, phone, row, taskLink, withFerry } from './ordo';

test('a status cycles from its icon, and done offers an Undo', async ({ page, app }) => {
	await withFerry(page, app());
	const shell = row(page, 'Shell completions');
	await shell.getByRole('button', { name: 'Todo, change status' }).click();
	await expect(shell.getByRole('button', { name: 'In Progress, change status' })).toBeVisible();
	await shell.getByRole('button', { name: 'In Progress, change status' }).click();
	await expect(shell.getByRole('button', { name: 'Completed, change status' })).toBeVisible();
	await page.getByRole('status').getByRole('button', { name: 'Undo' }).click();
	await expect(shell.getByRole('button', { name: 'In Progress, change status' })).toBeVisible();
});

test('categories and subtasks fold, and stay folded through a reload', async ({ page, app }) => {
	await withFerry(page, app());
	await page.getByRole('button', { name: 'Fold subtasks of Encrypt secrets with age' }).click();
	await expect(taskLink(page, 'Decrypt on apply')).toBeHidden();
	await page.getByRole('button', { name: 'Fold next' }).click();
	await expect(taskLink(page, 'Shell completions')).toBeHidden();
	await expect(page.getByRole('button', { name: 'Unfold next' })).toBeVisible();
	await page.reload();
	await expect(page.getByRole('button', { name: 'Unfold next' })).toBeVisible();
	await expect(taskLink(page, 'Decrypt on apply')).toBeHidden();
	await page.getByRole('button', { name: 'Unfold next' }).click();
	await expect(taskLink(page, 'Shell completions')).toBeVisible();
});

test('a note holding a task holding a task shows each under the other, indented by its depth and threaded by thin lines', async ({ page, app, build, stack }, info) => {
	const at = '2026-01-01T00:00:00Z';
	const line = (id: string, title: string, more: object = {}) => ({ id, title, status: 'todo', created_at: at, updated_at: at, ...more });
	const tree = {
		schema: 5,
		id: 'tree',
		name: 'Tree',
		created_at: at,
		updated_at: at,
		categories: [
			{
				id: 'c',
				name: 'Meetings',
				created_at: at,
				tasks: [
					line('n', 'Monday sync', { kind: 'note' }),
					line('a', 'Send the minutes', { parent_id: 'n' }),
					line('b', 'Attach the slides', { parent_id: 'a', status: 'completed' }),
					line('z', 'Book a room')
				]
			}
		]
	};
	await page.goto(app());
	const chooser = page.waitForEvent('filechooser');
	await page.getByRole('button', { name: 'Import a project' }).click();
	await (await chooser).setFiles({ name: 'tree.json', mimeType: 'application/json', buffer: Buffer.from(JSON.stringify(tree)) });
	const list = page.getByRole('list', { name: 'Tree' });
	const at_ = (id: string) => list.locator(`[data-key="t:${id}"]`);
	await expect(at_('n')).toBeVisible();
	const indent = (id: string) => at_(id).evaluate((el) => getComputedStyle(el).paddingLeft);
	expect(await Promise.all(['n', 'a', 'b', 'z'].map(indent))).toEqual(['0px', '24px', '48px', '0px']);
	const tops = await Promise.all(['n', 'a', 'b', 'z'].map(async (id) => (await at_(id).boundingBox())!.y));
	expect(tops).toEqual([...tops].sort((x, y) => x - y));
	const guides = (id: string) => at_(id).locator('span.w-px').count();
	expect(await Promise.all(['n', 'a', 'b', 'z'].map(guides)), 'from each open row down to its last child').toEqual([1, 2, 1, 0]);
	await expect(at_('a').getByText('1/1'), 'an open row counts nothing').toHaveCount(0);
	await shoot(page, 'tree', info.project.name);

	if (!phone(info)) {
		for (const key of ['j', 'j', 'j', 'z', 'a']) await page.keyboard.press(key);
		await expect(at_('b'), 'z a folds the row under the cursor').toHaveCount(0);
		for (const key of ['z', 'a']) await page.keyboard.press(key);
		await expect(at_('b')).toBeVisible();
	}

	await page.getByRole('button', { name: 'Fold subtasks of Send the minutes' }).click();
	await expect(at_('b')).toHaveCount(0);
	await expect(at_('a').getByText('1/1'), 'a folded row counts the done ones under it').toBeVisible();
	await shoot(page, 'tree-folded', info.project.name);
	await page.getByRole('button', { name: 'Fold rows under Monday sync' }).click();
	await expect(at_('a')).toHaveCount(0);
	await expect(at_('z')).toBeVisible();
	await page.getByRole('button', { name: 'Unfold rows under Monday sync' }).click();
	await expect(at_('a')).toBeVisible();
	await expect(at_('b'), 'the row under it is still folded').toHaveCount(0);
	await page.getByRole('button', { name: 'Unfold subtasks of Send the minutes' }).click();

	await at_('n').getByRole('link').click();
	await expect(pane(page).getByRole('list', { name: 'Rows under' }).getByRole('link')).toHaveText(['Send the minutes', 'Attach the slides']);
	await shoot(page, 'tree-task', info.project.name);
	await pane(page).getByRole('link', { name: 'Attach the slides' }).click();
	const above = pane(page).getByRole('navigation', { name: 'Rows above' });
	await expect(above.getByRole('link')).toHaveText(['Monday sync', 'Send the minutes']);
	await pane(page).getByRole('textbox', { name: 'Add a subtask' }).fill('Print the handouts');
	await page.keyboard.press('Enter');
	await expect(pane(page).getByRole('list', { name: 'Subtasks' }).getByRole('link')).toHaveText(['Print the handouts']);
	await above.getByRole('link', { name: 'Send the minutes' }).click();
	await expect(above.getByRole('link')).toHaveText(['Monday sync']);
	await pane(page).getByRole('textbox', { name: 'Add a note' }).fill('Ask who missed it');
	await page.keyboard.press('Enter');
	await expect(pane(page).getByRole('list', { name: 'Subtasks' }).getByRole('link')).toHaveText(['Attach the slides', 'Print the handouts', 'Ask who missed it']);
	await shoot(page, 'tree-add', info.project.name);

	if (phone(info)) await pane(page).getByRole('button', { name: 'Back' }).click();
	const deep = list.locator('[data-key]').filter({ hasText: 'Print the handouts' });
	await expect(deep).toHaveCSS('padding-left', '72px');
	await expect(list.locator('[data-key]').filter({ hasText: 'Ask who missed it' })).toHaveCSS('padding-left', '48px');

	if (build !== 'private') return;
	const served = stack.served!;
	const api = new Api({ server: served.url, token: await served.token(), cookie: false });
	const under = async () => {
		const [p] = (await api.sync([], {}, {})).projects.map((p) => readProject(JSON.stringify(p.data)) as unknown as Project);
		if (!p) return [];
		const rows = p.categories.flatMap((c) => c.tasks);
		const title = new Map(rows.map((t) => [t.id, t.title]));
		return rows.filter((t) => t.parent_id).map((t) => `${title.get(t.parent_id!)} > ${t.kind || 'task'} ${t.title}`);
	};
	await expect.poll(under, 'the server holds the rows added under a parent').toEqual([
		'Monday sync > task Send the minutes',
		'Send the minutes > task Attach the slides',
		'Attach the slides > task Print the handouts',
		'Send the minutes > note Ask who missed it'
	]);
});

test('the add sheet adds a task with its priority and colour, and Esc keeps what was typed', async ({ page, app }, info) => {
	await withFerry(page, app());
	await page.getByRole('button', { name: 'Add a task' }).click();
	const sheet = page.getByRole('dialog', { name: 'New task' });
	await sheet.getByRole('textbox', { name: 'New task' }).fill('Sign the release');
	await sheet.getByRole('button', { name: 'Priority' }).click();
	await page.getByRole('menuitemradio', { name: 'High' }).click();
	await sheet.getByRole('button', { name: 'Colour' }).click();
	await page.getByRole('menuitemradio', { name: 'Green' }).click();
	await shoot(page, 'add', info.project.name);
	await page.keyboard.press('Enter');
	await expect(sheet.getByRole('textbox', { name: 'New task' })).toHaveValue('');
	await expect(row(page, 'Sign the release').getByText('High')).toBeVisible();

	await sheet.getByRole('textbox', { name: 'New task' }).fill('Tag the commit');
	await page.keyboard.press('Escape');
	await expect(sheet).toBeHidden();
	await expect(taskLink(page, 'Tag the commit')).toBeVisible();
	// Each lands under the one before, chained as the phone adds them.
	const titles = await page.getByRole('list', { name: 'ferry' }).getByRole('link').allInnerTexts();
	const at = titles.findIndex((t) => t.startsWith('Sign the release'));
	expect(titles[at + 1]).toMatch(/^Tag the commit/);
});

test('a category menu adds notes and separators, pins and deletes with an Undo', async ({ page, app }, info) => {
	await withFerry(page, app());
	await page.getByRole('button', { name: 'next, top-level note menu' }).click();
	await page.getByRole('button', { name: 'Add a note' }).click();
	await page.getByRole('textbox', { name: 'Note' }).fill('Ask on the forum first');
	await page.keyboard.press('Enter');
	await expect(page.getByRole('list', { name: 'ferry' }).getByText('Ask on the forum first')).toBeVisible();

	await page.getByRole('button', { name: 'next, top-level note menu' }).click();
	await page.getByRole('button', { name: 'Add separator inside' }).click();
	await page.getByRole('textbox', { name: 'Separator label' }).fill('Later');
	await page.keyboard.press('Enter');
	await expect(page.getByRole('link', { name: 'Later' })).toBeVisible();

	await page.getByRole('button', { name: 'next, top-level note menu' }).click();
	await page.getByRole('button', { name: 'Pin' }).click();
	await expect(page.getByRole('button', { name: 'next, top-level note menu' }).locator('svg')).toHaveCount(1);

	await shoot(page, 'menu-adds', info.project.name);

	await page.getByRole('button', { name: 'v1.2.1, top-level note menu' }).click();
	await expect(page.getByRole('button', { name: 'New sub-category' })).toHaveCount(0);
	await page.getByRole('button', { name: 'Add next version' }).click();
	await expect(page.getByRole('button', { name: 'v1.4.0, top-level note menu' })).toBeVisible();

	await page.getByRole('button', { name: 'next, top-level note menu' }).click();
	await page.getByRole('button', { name: 'Delete top-level note' }).click();
	const confirm = page.getByRole('dialog', { name: 'Delete top-level note “next”?' });
	await expect(confirm).toContainText('Its 2 tasks go too.');
	await confirm.getByRole('button', { name: 'Delete' }).click();
	await expect(page.getByRole('button', { name: 'next, top-level note menu' })).toBeHidden();
	await page.getByRole('status').getByRole('button', { name: 'Undo' }).click();
	await expect(taskLink(page, 'Shell completions')).toBeVisible();
});
