import type { Page, TestInfo } from '@playwright/test';
import { expect } from './fixtures';
import { passphrase, type Served } from './serve';

export const ferry = new URL('../../assets/demo/ferry.json', import.meta.url).pathname;

export const phone = (info: TestInfo) => info.project.name.endsWith('-phone');

/** Waits for the empty app: its start compiles the wasm core, which can outlast expect's 5 s on a loaded machine. */
export const empty = (page: Page) => page.getByRole('heading', { name: 'No projects yet' }).waitFor();

/** Opens the app empty and imports the demo project, which it then shows. */
export async function withFerry(page: Page, url: string): Promise<void> {
	await page.goto(url);
	await empty(page);
	const chooser = page.waitForEvent('filechooser');
	await page.getByRole('button', { name: 'Import a project' }).click();
	await (await chooser).setFiles(ferry);
	await expect(page.getByRole('list', { name: 'ferry' })).toBeVisible();
}

/** A value the app keeps in this browser's IndexedDB, under meta. */
export function stored(page: Page, key: string): Promise<unknown> {
	return page.evaluate(
		(key) =>
			new Promise((ok) => {
				const open = indexedDB.open('ordo');
				open.onsuccess = () => {
					const get = open.result.transaction('meta').objectStore('meta').get(key);
					get.onsuccess = () => {
						open.result.close();
						ok(get.result);
					};
				};
			}),
		key
	);
}

/** A task's row on the list, by the start of its title. */
export function row(page: Page, title: string) {
	return page.getByRole('list', { name: 'ferry' }).locator('[data-key^="t:"]').filter({ has: page.getByRole('link', { name: new RegExp('^' + title) }) });
}

export function taskLink(page: Page, title: string) {
	return page.getByRole('list', { name: 'ferry' }).getByRole('link', { name: new RegExp('^' + title) });
}

/** The task's page on a phone, its pane beside the list on a wide screen. */
export function pane(page: Page) {
	return page.getByRole('article', { name: 'Task' });
}

/** No part of the page reaches past the viewport's width. */
export async function fitsWidth(page: Page): Promise<void> {
	const over = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
	expect(over).toBeLessThanOrEqual(0);
}

/** The task page's description while it is being edited. */
export function editor(page: Page) {
	return pane(page).getByRole('textbox', { name: 'Description' });
}

/** The task page's description as it reads, rendered. */
export function reading(page: Page) {
	return pane(page).getByRole('group', { name: 'Description' });
}

/** Opens the description for editing, from its placeholder or its rendered text. */
export async function openDescription(page: Page) {
	const field = editor(page);
	if (!(await field.isVisible())) await pane(page).getByRole('button', { name: 'Add a description' }).or(reading(page)).click();
	await expect(field).toBeFocused();
	return field;
}

/** Replaces the description and leaves the field, which saves it. */
export async function writeDescription(page: Page, text: string): Promise<void> {
	const field = await openDescription(page);
	await field.fill(text);
	await field.blur();
}

/** Makes a project from whichever "New project" the screen offers, and waits for its page. */
export async function createProject(page: Page, name: string): Promise<string> {
	await page.getByRole('button', { name: 'New project' }).filter({ visible: true }).first().click();
	await page.getByRole('textbox', { name: 'New project' }).fill(name);
	await page.keyboard.press('Enter');
	await expect(page.getByRole('heading', { level: 1 })).toContainText(name);
	return new URL(page.url()).pathname.split('/').pop()!;
}

/** The projects of the workspace: the sidebar on a wide screen, the drawer on a phone, opened by its button. */
export async function projects(page: Page, info: TestInfo) {
	if (!phone(info)) return page.getByRole('navigation', { name: 'Projects' });
	const drawer = page.getByRole('dialog', { name: 'Projects' });
	if (!(await drawer.isVisible())) await page.getByRole('button', { name: 'Projects', exact: true }).click();
	await expect(drawer).toBeVisible();
	await expect(drawer).toHaveCSS('translate', 'none');
	return drawer;
}

/** Puts the open project in a workspace, from its sheet. */
export async function groupOpen(page: Page, info: TestInfo, project: string, group: string): Promise<void> {
	const open = phone(info) ? page.getByRole('navigation', { name: 'Projects' }).filter({ visible: true }) : await projects(page, info);
	await open.getByRole('link', { name: project }).first().click();
	await page.getByRole('button', { name: 'Group' }).click();
	await page.getByRole('textbox', { name: 'Group' }).fill(group);
	await page.keyboard.press('Enter');
	await expect(page.getByRole('textbox', { name: 'Group' })).toBeHidden();
}

/** Signs this build in to the server by its passphrase and waits for that project's list. */
export async function signInWithPassphrase(page: Page, app: (p?: string) => string, build: string, s: Served, project = 'ferry'): Promise<void> {
	await page.goto(app(build === 'site' ? '/signin' : '/'));
	if (build === 'site') await page.getByLabel('Server address').fill(s.url);
	await page.getByLabel('Passphrase').fill(passphrase);
	await page.getByRole('button', { name: 'Sign in' }).click();
	await expect(page.getByRole('list', { name: project })).toBeVisible();
}
