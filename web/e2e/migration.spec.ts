import { readFileSync } from 'node:fs';
import { expect, shoot, test } from './fixtures';
import { empty, ferry, row } from './ordo';

test.skip(({ build }) => build !== 'site', 'the browser-only build keeps its projects in the page');

/** The raw copy of the project the page keeps, as the core answered it. */
function keptSchema(page: import('@playwright/test').Page): Promise<number> {
	return page.evaluate(
		() =>
			new Promise<number>((ok) => {
				const open = indexedDB.open('ordo');
				open.onsuccess = () => {
					const all = open.result.transaction('projects').objectStore('projects').getAll();
					all.onsuccess = () => {
						open.result.close();
						ok((JSON.parse(all.result[0].raw) as { schema: number }).schema);
					};
				};
			})
	);
}

test('a project stored with categories opens, edits and is kept as rows', async ({ page, app }, info) => {
	const old = readFileSync(ferry, 'utf8');
	const { id, name } = JSON.parse(old) as { id: string; name: string };
	await page.goto(app());
	await empty(page);
	await page.evaluate(
		([id, name, raw]) =>
			new Promise<void>((ok) => {
				const open = indexedDB.open('ordo');
				open.onsuccess = () => {
					const tx = open.result.transaction('projects', 'readwrite');
					tx.objectStore('projects').put({ id, name, stamp: '', raw });
					tx.oncomplete = () => {
						open.result.close();
						ok();
					};
				};
			}),
		[id, name, old]
	);
	expect(await keptSchema(page)).toBeLessThan(6);

	await page.goto(app(`/p/${id}`));
	await expect(page.getByRole('list', { name: 'ferry' })).toBeVisible();
	await expect(row(page, 'Shell completions for fish')).toBeVisible();
	await expect(page.getByRole('button', { name: 'next, top-level note menu' })).toBeVisible();
	await shoot(page, 'migrated', info.project.name);
	await expect.poll(() => keptSchema(page)).toBeGreaterThanOrEqual(6);

	await row(page, 'Shell completions for fish').getByRole('button').first().click();
	await page.reload();
	await expect(row(page, 'Shell completions for fish')).toBeVisible();
	await expect(page.getByRole('button', { name: 'v1.3.0, top-level note menu' })).toBeVisible();
	expect(await keptSchema(page)).toBeGreaterThanOrEqual(6);
});
