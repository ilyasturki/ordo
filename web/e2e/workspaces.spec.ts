import { expect, shoot, test } from './fixtures';
import { createProject, empty, groupOpen, phone, projects, stored } from './ordo';

/** Opens the workspace list from the block on top and picks one. */
async function switchTo(page: import('@playwright/test').Page, info: import('@playwright/test').TestInfo, name: string) {
	const nav = await projects(page, info);
	await nav.getByRole('button', { name: /^Workspace: / }).click();
	if (phone(info)) await nav.getByRole('list', { name: 'Workspaces' }).getByRole('button', { name }).click();
	else await page.getByRole('menu', { name: 'Workspaces' }).getByRole('menuitemradio', { name }).click();
}

const links = (nav: import('@playwright/test').Locator) => nav.locator('a[href*="/p/"]');

async function threeProjects(page: import('@playwright/test').Page, info: import('@playwright/test').TestInfo, app: (p?: string) => string) {
	await page.goto(app());
	await empty(page);
	const id: Record<string, string> = {};
	for (const name of ['Alpha', 'Beta', 'Gamma']) id[name] = await createProject(page, name);
	await page.goto(app(`/p/${id.Alpha}`));
	await groupOpen(page, info, 'Alpha', 'Perso');
	await page.goto(app(`/p/${id.Beta}`));
	await groupOpen(page, info, 'Beta', 'Work');
	return id;
}

test('workspaces list their projects, swap from the account block and are remembered', async ({ page, app }, info) => {
	const id = await threeProjects(page, info, app);
	await expect(page.getByRole('status')).toHaveCount(0);

	const nav = await projects(page, info);
	await expect(nav.getByRole('button', { name: 'Workspace: Work' })).toContainText('1 project');
	await expect(links(nav)).toHaveText(/^Beta/);
	await shoot(page, 'workspace-work', info.project.name);

	await switchTo(page, info, 'Perso');
	await expect(page).toHaveURL(new RegExp(`/p/${id.Alpha}$`));
	const again = await projects(page, info);
	await expect(again.getByRole('button', { name: 'Workspace: Perso' })).toBeVisible();
	await expect(links(again)).toHaveText(/^Alpha/);
	await expect(again.getByRole('link', { name: 'Beta' })).toHaveCount(0);
	await expect.poll(() => stored(page, 'workspace')).toBe('perso');

	// Another workspace's project, by its link, takes the workspace along; "Other" shows as it has a project.
	await page.goto(app(`/p/${id.Gamma}`));
	const other = await projects(page, info);
	await expect(other.getByRole('button', { name: 'Workspace: Other' })).toBeVisible();
	if (phone(info)) {
		await other.getByRole('button', { name: /^Workspace: / }).click();
		await expect(other.getByRole('list', { name: 'Workspaces' }).getByRole('button')).toHaveText([/Perso/, /Work/, /Other/]);
		await shoot(page, 'workspace-list', info.project.name);
	} else {
		await other.getByRole('button', { name: /^Workspace: / }).click();
		const menu = page.getByRole('menu', { name: 'Workspaces' });
		await expect(menu.getByRole('menuitemradio')).toHaveText([/Perso\s+1\s*$/, /Work\s+1\s*$/, /Other\s+1\s*$/]);
		await expect(menu.getByRole('menuitemradio', { name: 'Work 1' })).toBeVisible();
		await expect(menu).not.toContainText(',');
		await shoot(page, 'workspace-list', info.project.name);
	}
});

test('a pinned project leads the list, then the latest change', async ({ page, app }, info) => {
	const id = await threeProjects(page, info, app);
	await switchTo(page, info, 'Other');
	await page.goto(app(`/p/${id.Gamma}`));
	const other = await createProject(page, 'Delta');
	await groupOpen(page, info, 'Delta', '');
	expect(other).toBeTruthy();

	const nav = await projects(page, info);
	await expect(nav.getByRole('heading', { name: 'Pinned' })).toHaveCount(0);
	await expect(links(nav)).toHaveText([/^Delta/, /^Gamma/]);

	await nav.getByRole('link', { name: 'Gamma' }).click();
	await expect(page.getByRole('dialog', { name: 'Projects' })).toBeHidden();
	await expect(page.getByRole('heading', { level: 1 })).toContainText('Gamma');
	await page.getByRole('navigation', { name: 'Projects' }).filter({ visible: true }).getByRole('link', { name: 'Gamma' }).click();
	await page.getByRole('button', { name: 'Pin' }).click();
	await expect(page.getByRole('status')).toHaveCount(0);

	const pinned = await projects(page, info);
	await expect(pinned.getByRole('heading', { name: 'Pinned' })).toBeVisible();
	await expect(pinned.getByRole('heading', { name: 'Recent' })).toBeVisible();
	await expect(links(pinned)).toHaveText([/^Gamma/, /^Delta/]);
	await shoot(page, 'pinned', info.project.name);

	if (phone(info)) {
		await page.keyboard.press('Escape');
		await expect(page.getByRole('dialog', { name: 'Projects' })).toBeHidden();
		const tabs = page.getByRole('navigation', { name: 'Projects' }).filter({ visible: true });
		await expect(tabs.getByRole('link', { name: 'Gamma' }).locator('svg')).toHaveCount(1);
		await expect(tabs.getByRole('link', { name: 'Delta' }).locator('svg')).toHaveCount(0);
		await shoot(page, 'pinned-tab', info.project.name);
	}
});

test('the phone has a drawer, the wide screen a sidebar, and between them a button', async ({ page, app }, info) => {
	await page.goto(app());
	await empty(page);
	await createProject(page, 'Alpha');
	const button = page.getByRole('button', { name: 'Projects', exact: true });
	const sidebar = page.getByRole('navigation', { name: 'Projects' });

	await page.setViewportSize({ width: 1100, height: 800 });
	await expect(button).toBeHidden();
	await expect(sidebar).toBeVisible();

	await page.setViewportSize({ width: 1000, height: 800 });
	await expect(sidebar).toBeHidden();
	await button.click();
	const drawer = page.getByRole('dialog', { name: 'Projects' });
	await expect(drawer.getByRole('link', { name: 'Alpha' })).toBeVisible();
	await expect(drawer).toHaveCSS('translate', 'none');
	await shoot(page, 'drawer', info.project.name);

	await page.setViewportSize({ width: 1100, height: 800 });
	await expect(drawer).toBeHidden();
	await expect(sidebar).toBeVisible();

	await page.setViewportSize({ width: 390, height: 800 });
	await button.click();
	await page.keyboard.press('Escape');
	await expect(drawer).toBeHidden();
});

test('between the phone and the sidebar the drawer reaches the project sheet and the workspaces', async ({ page, app }, info) => {
	const id = await threeProjects(page, info, app);
	await page.setViewportSize({ width: 960, height: 800 });
	await page.goto(app(`/p/${id.Beta}`));
	await expect(page.getByRole('navigation', { name: 'Projects' })).toBeHidden();

	const drawer = page.getByRole('dialog', { name: 'Projects' });
	await page.getByRole('button', { name: 'Projects', exact: true }).click();
	await expect(drawer).toHaveCSS('translate', 'none');
	await drawer.getByRole('link', { name: 'Beta' }).click();
	await expect(drawer).toBeHidden();
	const sheet = page.getByRole('dialog').filter({ has: page.getByRole('heading', { name: 'Beta' }) });
	for (const action of ['Rename', 'Pin', 'Group']) await expect(sheet.getByRole('button', { name: action })).toBeVisible();
	await shoot(page, 'sheet-960', info.project.name);
	await sheet.getByRole('button', { name: 'Pin' }).click();
	await expect(page.getByRole('status')).toHaveCount(0);

	await page.getByRole('button', { name: 'Projects', exact: true }).click();
	await expect(drawer).toHaveCSS('translate', 'none');
	await expect(drawer.getByRole('heading', { name: 'Pinned' })).toBeVisible();
	await drawer.getByRole('button', { name: /^Workspace: / }).click();
	await drawer.getByRole('list', { name: 'Workspaces' }).getByRole('button', { name: 'Perso' }).click();
	await expect(page).toHaveURL(new RegExp(`/p/${id.Alpha}$`));
});
