import { expect, test } from './fixtures';
import { ferry } from './ordo';

const homelab = new URL('../../assets/demo/homelab.json', import.meta.url).pathname;
const homelabId = 'b7d2e9f4-61a3-4f8c-a0b5-3c9d1e7f2a46';

test.skip(({ build }) => build !== 'private', 'only the private build starts on the server’s copy');

test('a link to a project opens it when the first sync brings it', async ({ page, app, served }) => {
	served.add(ferry);
	served.add(homelab);
	let release!: () => void;
	const held = new Promise<void>((r) => (release = r));
	await page.route('**/api/sync', async (route) => {
		await held;
		await route.continue();
	});
	const syncing = page.waitForRequest('**/api/sync');
	await page.goto(app(`/p/${homelabId}`));
	await syncing;
	await expect(page.getByText('Opening…').or(page.getByRole('heading', { name: 'No projects yet' }))).toBeVisible();
	release();
	await expect(page.getByRole('list', { name: 'homelab' })).toBeVisible();
	await expect(page).toHaveURL(app(`/p/${homelabId}`));
	await page.goto(app());
	await expect(page).toHaveURL(app(`/p/${homelabId}`));
});

test('a link to a project the server lacks opens the first project', async ({ page, app, served }) => {
	served.add(ferry);
	await page.goto(app('/p/00000000-0000-4000-8000-000000000000'));
	await expect(page.getByRole('list', { name: 'ferry' })).toBeVisible();
});
