import { goto } from '$app/navigation';
import type { Local } from '#lib/local.svelte.ts';
import { categoryVisible } from '#lib/model/filter.ts';
import { app } from '#lib/paths.ts';
import { download, ui } from './ui.svelte';

/** Asks for a project file and adds it as a new project, then shows it. */
export function importProject(local: Local): void {
	const input = document.createElement('input');
	input.type = 'file';
	input.accept = '.json,application/json';
	input.onchange = async () => {
		const file = input.files?.[0];
		if (!file) return;
		try {
			const id = await local.import(await file.text());
			await goto(app(`/p/${id}`));
		} catch (error) {
			local.say(`Can't import ${file.name}: ${error instanceof Error ? error.message : String(error)}`);
		}
	};
	input.click();
}

/** Downloads the project as ordo writes its file, under the name ordo gives it. */
export function exportProject(local: Local, pid: string): void {
	const raw = local.export(pid);
	if (raw) download(`${pid}.json`, raw);
}

/** Asks the label of a separator to put above a top-level note. */
export function addAbove(local: Local, pid: string, note: string): void {
	// A category list hides every row under no note.
	if (!categoryVisible(local.view(pid).filter, { id: '', name: '', created_at: '', tasks: [] })) {
		ui.sheet = undefined;
		local.say('Clear the filter to add a separator here');
	} else ui.sheet = { kind: 'line', pid, cat: '', above: note, type: 'separator' };
}
