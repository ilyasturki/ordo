<script lang="ts">
	import { goto } from '$app/navigation';
	import type { Local } from '#lib/local.svelte.ts';
	import { noteGroups, reversedCategories } from '#lib/model/project.ts';
	import { app, site } from '#lib/paths.ts';
	import { exportProject, importProject } from './actions';
	import IconButton from './IconButton.svelte';
	import Menu from './Menu.svelte';
	import MenuItem from './MenuItem.svelte';
	import { ui } from './ui.svelte';

	let { local, pid }: { local: Local; pid: string } = $props();

	let open = $state(false);

	async function reverse() {
		const project = local.project(pid);
		if (project) await local.perform(pid, { action: 'category.reverse', ids: reversedCategories(project) });
	}
	let anchor: HTMLButtonElement | undefined = $state();
</script>

<IconButton bind:el={anchor} icon="more" label="More options" onclick={() => (open = !open)} aria-haspopup="menu" aria-expanded={open} />
<Menu bind:open {anchor} align="end" label="Project">
	<MenuItem icon="newFolder" label="New top-level note" keys="A" onclick={() => (ui.sheet = { kind: 'newCategory', pid })} />
	<MenuItem icon="categories" label="Top-level rows" onclick={() => void goto(app(`/p/${pid}/categories`))} />
	{#if noteGroups(local.project(pid)!).length > 1}
		<MenuItem icon="reverse" label="Reverse top-level order" onclick={() => void reverse()} />
	{/if}
	<MenuItem icon="download" label="Export project" onclick={() => exportProject(local, pid)} />
	<MenuItem icon="upload" label="Import a project" onclick={() => importProject(local)} />
	<MenuItem icon="delete" label="Delete project" danger onclick={() => (ui.sheet = { kind: 'deleteProject', pid })} />
	<hr class="my-2 border-outline-variant" />
	{#if local.synced}
		<MenuItem icon="devices" label="Devices" onclick={() => void goto(app('/devices'))} />
	{:else if site}
		<MenuItem icon="sync" label="Connect to ordo serve" onclick={() => void goto(app('/signin'))} />
	{/if}
	<MenuItem icon="keyboard" label="Keyboard shortcuts" keys="?" onclick={() => (ui.sheet = { kind: 'help' })} />
</Menu>
