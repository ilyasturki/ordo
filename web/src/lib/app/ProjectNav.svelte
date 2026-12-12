<script lang="ts">
	import { goto } from '$app/navigation';
	import type { Local } from '#lib/local.svelte.ts';
	import { since } from '#lib/model/project.ts';
	import { app, site } from '#lib/paths.ts';
	import { importProject } from './actions';
	import Icon from './Icon.svelte';
	import Menu from './Menu.svelte';
	import MenuItem from './MenuItem.svelte';
	import { ui } from './ui.svelte';

	// The projects of the workspace on screen: the sidebar of a wide screen, the drawer elsewhere. The
	// block on top names the workspace and opens the others; a tap on the open project opens its sheet.
	let { local, pid, drawer = false }: { local: Local; pid: string; drawer?: boolean } = $props();

	const here = $derived(local.workspaces.find((w) => w.key === local.workspace));
	const pinned = $derived(local.inWorkspace.filter((p) => p.pinned));
	const recent = $derived(local.inWorkspace.filter((p) => !p.pinned));
	const tones = ['bg-primary-container text-on-primary-container', 'bg-secondary-container text-on-secondary-container', 'bg-tertiary-container text-on-tertiary-container'];

	let now = $state(Date.now());
	let choosing = $state(false);
	let menu = $state(false);
	let anchor: HTMLButtonElement | undefined = $state();

	$effect(() => {
		const tick = setInterval(() => (now = Date.now()), 60_000);
		return () => clearInterval(tick);
	});

	function tone(key: string): string {
		const at = local.workspaces.findIndex((w) => w.key === key);
		return tones[Math.max(0, at) % tones.length];
	}

	async function pick(key: string) {
		choosing = false;
		await local.setWorkspace(key);
		const first = local.inWorkspace[0];
		if (drawer) ui.drawer = false;
		if (first && first.id !== pid) await goto(app(`/p/${first.id}`), { replace: true });
	}

	function open(e: MouseEvent, id: string) {
		if (e.metaKey || e.ctrlKey || e.shiftKey) return;
		if (id === pid) {
			e.preventDefault();
			if (drawer) ui.drawer = false;
			ui.sheet = { kind: 'project', pid };
		} else if (drawer) {
			e.preventDefault();
			ui.drawer = false;
			void goto(app(`/p/${id}`), { replace: true });
		}
	}

	const row = 'text-label-large flex h-12 items-center gap-3 rounded-full px-4 outline-primary focus-visible:outline-2';
	const foot = 'text-label-large flex h-12 cursor-pointer items-center gap-3 rounded-full px-4 text-on-surface-variant outline-primary hover:bg-on-surface/8 focus-visible:outline-2';
</script>

{#snippet avatar(key: string, name: string, size: string)}
	<span aria-hidden="true" class={['text-label-large grid shrink-0 place-items-center rounded-full uppercase', size, tone(key)]}>{name.slice(0, 1)}</span>
{/snippet}

{#snippet projects(title: string, list: typeof pinned)}
	<h2 class="text-label-medium px-4 pt-3 pb-1 text-on-surface-variant">{title}</h2>
	<ul class="flex flex-col">
		{#each list as p (p.id)}
			<li>
				<a
					href={app(`/p/${p.id}`)}
					aria-current={p.id === pid ? 'page' : undefined}
					onclick={(e) => open(e, p.id)}
					class={[row, p.id === pid ? 'bg-secondary-container text-on-secondary-container' : 'text-on-surface-variant hover:bg-on-surface/8']}
				>
					<span class="min-w-0 flex-1 truncate">{p.name}</span>
					{#if p.pinned}<Icon name="pin" class="size-[18px]" />{/if}
					<small aria-hidden="true" class="text-label-medium shrink-0 opacity-72">{since(p.updated_at, now)}</small>
				</a>
			</li>
		{/each}
	</ul>
{/snippet}

<nav aria-label="Projects" class={['flex flex-col overflow-y-auto px-3 pb-4', drawer ? 'h-full pt-[max(0.75rem,env(safe-area-inset-top))]' : 'h-full pt-3']}>
	{#if !drawer}
		<p class="text-title-medium flex h-14 items-center gap-3 px-4">
			<img src="/icon.svg" alt="" class="size-6" />Ordo
		</p>
	{/if}
	{#if here}
		<button
			bind:this={anchor}
			type="button"
			aria-label={`Workspace: ${here.name}`}
			aria-haspopup={drawer ? undefined : 'menu'}
			aria-expanded={drawer ? choosing : menu}
			class="flex h-14 w-full cursor-pointer items-center gap-3 rounded-lg px-3 text-left outline-primary hover:bg-on-surface/8 focus-visible:outline-2"
			onclick={() => (drawer ? (choosing = !choosing) : (menu = !menu))}
		>
			{@render avatar(here.key, here.name, 'size-9')}
			<span class="min-w-0 flex-1">
				<span class="text-title-small block truncate">{here.name}</span>
				<span class="text-body-small block text-on-surface-variant">{here.count} {here.count === 1 ? 'project' : 'projects'}</span>
			</span>
			<Icon name={drawer && choosing ? 'expandLess' : 'expandMore'} class="size-6 text-on-surface-variant" />
		</button>
	{/if}

	{#if drawer && choosing}
		<ul aria-label="Workspaces" class="mt-1 flex flex-col">
			{#each local.workspaces as w (w.key)}
				<li>
					<button
						type="button"
						aria-current={w.key === local.workspace ? 'true' : undefined}
						class={[row, 'w-full cursor-pointer text-left', w.key === local.workspace ? 'bg-secondary-container text-on-secondary-container' : 'text-on-surface-variant hover:bg-on-surface/8']}
						onclick={() => void pick(w.key)}
					>
						{@render avatar(w.key, w.name, 'size-8')}
						<span class="min-w-0 flex-1 truncate">{w.name}</span>
						<small class="text-label-medium">{w.count}</small>
					</button>
				</li>
			{/each}
		</ul>
	{:else}
		{#if pinned.length}{@render projects('Pinned', pinned)}{/if}
		{#if recent.length}{@render projects(pinned.length ? 'Recent' : 'Projects', recent)}{/if}
	{/if}

	<div class="mt-2 flex flex-col border-t border-outline-variant pt-2">
		<button type="button" class={foot} onclick={() => ((ui.drawer = false), (ui.sheet = { kind: 'newProject' }))}>
			<Icon name="add" />New project
		</button>
		{#if !drawer}
			<button type="button" class={foot} onclick={() => importProject(local)}>
				<Icon name="upload" />Import a project
			</button>
		{/if}
		{#if local.synced || site}
			<a href={app(local.synced ? '/devices' : '/signin')} class={foot} onclick={() => (ui.drawer = false)}>
				<Icon name={local.synced ? 'devices' : 'sync'} />{local.synced ? 'Devices' : 'Connect to ordo serve'}
			</a>
		{/if}
	</div>
</nav>

{#if !drawer}
	<Menu bind:open={menu} {anchor} label="Workspaces">
		{#each local.workspaces as w (w.key)}
			<MenuItem label={w.name} detail={String(w.count)} checked={w.key === local.workspace} onclick={() => void pick(w.key)}>
				{#snippet leading()}{@render avatar(w.key, w.name, 'size-6')}{/snippet}
			</MenuItem>
		{/each}
	</Menu>
{/if}
