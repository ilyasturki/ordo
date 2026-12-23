<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { tick, untrack } from 'svelte';
	import Drawer from '#lib/app/Drawer.svelte';
	import Overview from '#lib/app/Overview.svelte';
	import IconButton from '#lib/app/IconButton.svelte';
	import Icon from '#lib/app/Icon.svelte';
	import ProjectList from '#lib/app/ProjectList.svelte';
	import ProjectMenu from '#lib/app/ProjectMenu.svelte';
	import ProjectNav from '#lib/app/ProjectNav.svelte';
	import ProjectTabs from '#lib/app/ProjectTabs.svelte';
	import Sheets from '#lib/app/Sheets.svelte';
	import { onKey } from '#lib/app/keys.ts';
	import { gotoInPlace, overviewQuery, resetList, ui, wide } from '#lib/app/ui.svelte.ts';
	import type { Category } from '#lib/core/types.ts';
	import { lines, search, target } from '#lib/model/board.ts';
	import { active, hasValues, toFile } from '#lib/model/filter.ts';
	import { groupKey } from '#lib/model/project.ts';
	import { app } from '#lib/paths.ts';
	import { session } from '#lib/session.svelte.ts';

	let { children } = $props();

	const local = session.local!;
	const pid = $derived(page.params.pid ?? '');
	const project = $derived(local.project(pid));
	const view = $derived(local.view(pid));
	const filterKey = $derived(JSON.stringify(toFile(view.filter)));
	const overview = $derived(page.url.searchParams.get('vue') === 'grille');
	const shown = $derived.by(() => {
		if (!project) return [];
		const held = new Set(ui.held);
		if (ui.query.trim()) return search(lines(project, view.filter, { held }), ui.query);
		return lines(project, view.filter, { peek: ui.peek, held, folds: overview ? new Set() : new Set(view.folds) });
	});
	const taskOpen = $derived(page.route.id !== '/app/p/[pid]');
	const named = (c: Category | undefined) => (c && !c.loose ? c.name : undefined);
	const title = $derived(project ? (overview ? project.name : named(target(project, view.filter, ui.focus)) ?? project.name) : '');
	const space = $derived(project ? groupKey(project) : undefined);

	let list: HTMLElement | undefined = $state();
	let bar: HTMLElement | undefined = $state();
	let scrolled = $state(false);
	let searchField: HTMLInputElement | undefined = $state();

	$effect(() => {
		const id = pid;
		untrack(() => {
			if (local.project(id)) void local.setCurrent(id);
			resetList();
			ui.cursor = page.params.tid ? 't:' + page.params.tid : '';
			ui.focus = undefined;
			ui.searching = false;
			ui.query = '';
		});
	});

	$effect(() => {
		filterKey;
		resetList();
	});

	// Opening a project, from a link or a regroup, takes its workspace along.
	$effect(() => {
		const key = space;
		if (key !== undefined) untrack(() => void local.setWorkspace(key));
		ui.drawer = false;
	});

	const awaitingSync = $derived(!project && session.sync !== undefined && session.sync.lastSync === 0 && !session.sync.trouble);

	$effect(() => {
		if (project) {
			untrack(() => void local.setCurrent(pid));
			return;
		}
		if (!awaitingSync && !local.projects.some((p) => p.id === pid)) {
			const next = local.projects[0];
			void goto(next ? app(`/p/${next.id}`) : app(), { replace: true });
		}
	});

	$effect(() => {
		if (ui.searching) void tick().then(() => searchField?.focus());
	});

	// The category with the most rows in sight names the bar; a jump holds it until the next scroll.
	function measure() {
		if (!list) return;
		const box = list.getBoundingClientRect();
		const top = Math.max(box.top, bar && getComputedStyle(bar).position === 'sticky' ? bar.getBoundingClientRect().bottom : 0);
		const bottom = Math.min(box.bottom, innerHeight);
		const cats = new Map<string, string>();
		for (const l of shown) cats.set(l.key, l.cat);
		const pixels = new Map<string, number>();
		for (const el of list.querySelectorAll<HTMLElement>('[data-key]')) {
			const cat = cats.get(el.dataset.key!);
			if (!cat) continue;
			const r = el.getBoundingClientRect();
			const seen = Math.min(r.bottom, bottom) - Math.max(r.top, top);
			if (seen > 0) pixels.set(cat, (pixels.get(cat) ?? 0) + seen);
		}
		let best: string | undefined;
		for (const [cat, n] of pixels) if (best === undefined || n > pixels.get(best)!) best = cat;
		ui.focus = best;
		scrolled = (list.scrollTop || scrollY) > 0;
	}

	let frame = 0;
	function onScroll() {
		cancelAnimationFrame(frame);
		frame = requestAnimationFrame(measure);
	}

	$effect(() => {
		shown;
		void tick().then(measure);
	});

	$effect(() => {
		const key = ui.jump;
		// A narrow screen hides the list behind another page: the jump waits for it.
		if (!key || !list || overview || (taskOpen && !wide())) return;
		void tick().then(() => {
			const el = list?.querySelector<HTMLElement>(`[data-key="${key}"]`) ?? list?.querySelector<HTMLElement>(`[data-line="${key}"]`);
			if (el) el.style.scrollMarginTop = `${bar?.offsetHeight ?? 0}px`;
			el?.scrollIntoView({ block: key.startsWith('t:') ? 'center' : 'start' });
			ui.cursor = key;
			ui.jump = undefined;
		});
	});

	function keydown(e: KeyboardEvent) {
		if (project && onKey(e, { local, project, lines: shown, taskOpen, overview })) e.preventDefault();
	}

	function closeSearch() {
		ui.searching = false;
		ui.query = '';
	}
</script>

<svelte:window onkeydown={keydown} onscroll={onScroll} onresize={onScroll} />

{#if project}
	<div
		class={[
			'wide:grid wide:h-dvh wide:overflow-hidden',
			taskOpen
				? 'wide:grid-cols-[minmax(0,1fr)_minmax(0,1fr)] side:grid-cols-[15rem_minmax(0,1fr)_minmax(0,1fr)]'
				: overview
					? 'wide:grid-cols-[minmax(0,1fr)] side:grid-cols-[15rem_minmax(0,1fr)]'
					: 'wide:grid-cols-[minmax(0,48rem)] side:grid-cols-[15rem_minmax(0,48rem)]'
		]}
	>
		<div class="hidden border-r border-outline-variant side:block side:min-h-0">
			<ProjectNav {local} {pid} />
		</div>

		<section
			bind:this={list}
			onscroll={onScroll}
			aria-label="Tasks"
			class={['relative min-w-0 wide:flex wide:min-h-0 wide:flex-col wide:overflow-y-auto', taskOpen && 'max-wide:hidden']}
		>
			<header
				bind:this={bar}
				class={['sticky top-0 z-20 pt-[env(safe-area-inset-top)]', scrolled && !ui.searching ? 'bg-surface-container' : 'bg-surface']}
			>
				{#if ui.searching}
					<div class="flex h-16 items-center px-2">
						<label class="flex h-12 min-w-0 flex-1 items-center rounded-full bg-surface-container-high pr-1">
							<IconButton icon="back" label="Close search" onclick={closeSearch} />
							<input
								bind:this={searchField}
								bind:value={ui.query}
								type="search"
								placeholder={`Search ${project.name}`}
								aria-label="Search"
								enterkeyhint="search"
								onkeydown={(e) => {
									if (e.key === 'Escape') {
										e.preventDefault();
										closeSearch();
									} else if (e.key === 'Enter') searchField?.blur();
								}}
								class="text-body-large min-w-0 flex-1 bg-transparent outline-none placeholder:text-on-surface-variant [&::-webkit-search-cancel-button]:hidden"
							/>
							{#if ui.query}<IconButton icon="close" label="Clear" onclick={() => (ui.query = '')} />{/if}
						</label>
					</div>
				{:else}
					<div class="flex h-16 items-center pr-1 pl-1 side:pl-4">
						<IconButton icon="menu" label="Projects" class="side:hidden" tone="plain" onclick={() => (ui.drawer = true)} />
						<h1 class="text-title-large min-w-0 flex-1 truncate pl-2 side:pl-0" aria-live="polite">
							{#if title !== project.name}<span class="sr-only">{project.name}: </span>{/if}{title}
						</h1>
						{#if session.sync?.trouble || local.broken[pid]}
							<IconButton icon="cloudOff" label="Not synced" tone="error" onclick={() => (ui.sheet = { kind: 'sync' })} />
						{/if}
						<IconButton
							icon={overview ? 'categories' : 'overview'}
							label={overview ? 'List' : 'Overview'}
							tone={overview ? 'primary' : 'muted'}
							onclick={() => void gotoInPlace(app(`/p/${pid}`) + (overview ? '' : overviewQuery))}
						/>
						<IconButton icon="search" label="Search" onclick={() => (ui.searching = true)} />
						<IconButton
							icon={hasValues(view.filter) && !active(view.filter) ? 'filterOff' : 'filter'}
							label={active(view.filter) ? 'Filter, on' : hasValues(view.filter) ? 'Filter, off' : 'Filter'}
							tone={active(view.filter) ? 'primary' : 'muted'}
							onclick={() => (ui.sheet = { kind: 'filter', pid })}
						/>
						<ProjectMenu {local} {pid} />
					</div>
					<div class="wide:hidden"><ProjectTabs {local} {pid} /></div>
				{/if}
			</header>

			<div class="wide:flex-1">
				{#if overview}
					<Overview {local} {project} lines={shown} />
				{:else}
					<ProjectList {local} {project} lines={shown} top={() => bar?.getBoundingClientRect().bottom ?? 0} />
				{/if}
			</div>

			{#if !ui.searching}
				<button
					type="button"
					aria-label="Add a task"
					title="Add a task (a)"
					class={[
						'fixed right-4 z-30 grid size-14 cursor-pointer place-items-center rounded-lg bg-primary-container text-on-primary-container shadow-md transition-[bottom] outline-primary hover:shadow-lg focus-visible:outline-2 wide:sticky wide:my-4 wide:mr-4 wide:ml-auto wide:shrink-0',
						local.snack ? 'bottom-20' : 'bottom-[max(1rem,env(safe-area-inset-bottom))]',
						'wide:bottom-4'
					]}
					onclick={() => {
						ui.sheet = { kind: 'add', pid, cat: target(project, view.filter, ui.focus)?.id ?? '' };
					}}
				>
					<Icon name="add" />
				</button>
			{/if}
		</section>

		{#if taskOpen}
			<div class="min-w-0 wide:min-h-0 wide:p-2 wide:pl-0">
				{@render children()}
			</div>
		{/if}
	</div>

	{#if ui.drawer}<Drawer {local} {pid} />{/if}
	<Sheets {local} />
{:else if awaitingSync}
	<p class="text-body-large p-4 text-on-surface-variant" aria-busy="true">Opening…</p>
{/if}
