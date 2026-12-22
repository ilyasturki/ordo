<script lang="ts">
	import { page } from '$app/state';
	import Icon from '#lib/app/Icon.svelte';
	import IconButton from '#lib/app/IconButton.svelte';
	import { Reorder } from '#lib/app/reorder.svelte.ts';
	import { gotoInPlace, ui, wide } from '#lib/app/ui.svelte.ts';
	import type { Category } from '#lib/core/types.ts';
	import { categoryVisible } from '#lib/model/filter.ts';
	import { noteGroups } from '#lib/model/project.ts';
	import { app } from '#lib/paths.ts';
	import { session } from '#lib/session.svelte.ts';

	// The phone's categories page: each category with its menu, and moves where the phone drags.
	const local = session.local!;
	const pid = $derived(page.params.pid ?? '');
	const project = $derived(local.project(pid));
	const drag = new Reorder();
	let bar: HTMLElement | undefined = $state();
	// A drop's order stays on screen until its edit lands.
	let landing: string[] | undefined = $state.raw();

	const cats = $derived.by(() => {
		const all = project ? noteGroups(project) : [];
		if (!landing) return all;
		const at = new Map(landing.map((id, i) => [id, i]));
		return [...all].sort((a, b) => (at.get(a.id) ?? Infinity) - (at.get(b.id) ?? Infinity));
	});

	function press(e: PointerEvent, cat: Category) {
		const items = (e.currentTarget as HTMLElement).parentElement?.children;
		if (!items) return;
		drag.press(e, {
			key: cat.id,
			items: [...items] as HTMLElement[],
			top: () => bar?.getBoundingClientRect().bottom ?? 0,
			drop: (order) => void land(cat, order)
		});
	}

	async function land(cat: Category, ids: string[]) {
		landing = ids;
		const before = ids[ids.indexOf(cat.id) + 1] ?? '';
		await local.perform(pid, { action: 'category.place', cat: cat.id, before }, { quiet: true });
		if (landing === ids) landing = undefined;
	}

	/** Moves a category one place, by naming the one it lands above. */
	function shift(cat: Category, up: boolean) {
		const at = cats.findIndex((c) => c.id === cat.id);
		const to = at + (up ? -1 : 1);
		if (to < 0 || to >= cats.length) return;
		const before = up ? cats[to].id : (cats[to + 1]?.id ?? '');
		void local.perform(pid, { action: 'category.place', cat: cat.id, before }, { quiet: true });
	}

	function go(cat: Category) {
		if (!categoryVisible(local.view(pid).filter, cat)) {
			local.say(`“${cat.name}” is hidden by the filter`);
			return;
		}
		ui.jump = cat.id;
		if (!wide()) void gotoInPlace(app(`/p/${pid}`));
	}

	function back() {
		void gotoInPlace(app(`/p/${pid}`));
	}
</script>

{#if project}
	<article aria-label="Top-level rows" class="flex min-h-dvh flex-col bg-surface wide:h-full wide:min-h-0 wide:overflow-y-auto wide:rounded-xl wide:bg-surface-container-low">
		<header bind:this={bar} class="sticky top-0 z-20 flex h-16 shrink-0 items-center gap-1 bg-inherit px-1 wide:h-14 wide:px-2">
			<IconButton icon="back" label="Back" tone="plain" class="wide:hidden" onclick={back} />
			<h1 class="text-title-large min-w-0 flex-1 truncate px-3">{project.name} top-level rows</h1>
			<IconButton icon="add" label="New top-level note" onclick={() => (ui.sheet = { kind: 'newCategory', pid })} />
			<IconButton icon="close" label="Close" class="max-wide:hidden" onclick={back} />
		</header>
		<div
			{@attach drag.surface}
			role="list"
			aria-label="Top-level rows"
			class={['px-2 pb-24 select-none [-webkit-touch-callout:none]', drag.key && 'cursor-grabbing [&_*]:cursor-grabbing']}
		>
			{#each cats as cat, at (cat.id)}
				<div role="listitem" data-line={cat.id} class={drag.look(cat.id)} style:transform={drag.transform(cat.id)} onpointerdown={(e) => press(e, cat)}>
					{#if drag.key === cat.id}<span class="absolute inset-0 -z-10 rounded-lg bg-surface-container-high shadow-lg"></span>{/if}
					<div class="flex min-h-14 items-center rounded-lg pr-1 pl-2 hover:bg-on-surface/8">
						<button
							type="button"
							class="text-title-medium min-w-0 flex-1 cursor-pointer truncate rounded-lg px-3 py-3 text-left outline-primary focus-visible:outline-2"
							onclick={() => go(cat)}
						>
							{cat.name}{#if cat.pinned}<Icon name="pin" class="ml-1 inline size-[1em] align-[-0.125em] text-on-surface-variant" />{/if}
						</button>
						<IconButton icon="arrowUp" label={`Move ${cat.name} up`} disabled={at === 0} onclick={() => shift(cat, true)} />
						<IconButton icon="arrowDown" label={`Move ${cat.name} down`} disabled={at === cats.length - 1} onclick={() => shift(cat, false)} />
						<IconButton icon="more" label={`Edit ${cat.name}`} onclick={() => (ui.sheet = { kind: 'category', pid, cat: cat.id })} />
					</div>
				</div>
			{:else}
				<p class="text-body-large px-4 py-16 text-center text-on-surface-variant">No top-level notes yet</p>
			{/each}
		</div>
	</article>
{/if}
