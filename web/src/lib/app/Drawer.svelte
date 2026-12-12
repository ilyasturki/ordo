<script lang="ts">
	import type { Local } from '#lib/local.svelte.ts';
	import ProjectNav from './ProjectNav.svelte';
	import { ui } from './ui.svelte';

	// The projects where the sidebar isn't shown: from the left edge, over a scrim. Esc and a tap outside close it.
	let { local, pid }: { local: Local; pid: string } = $props();

	let dialog: HTMLDialogElement;

	$effect(() => {
		if (!dialog.open) dialog.showModal();
		const grown = matchMedia('(width >= 68rem)');
		const close = () => grown.matches && (ui.drawer = false);
		grown.addEventListener('change', close);
		return () => grown.removeEventListener('change', close);
	});

	function click(e: MouseEvent) {
		if (e.target === dialog) ui.drawer = false;
	}
</script>

<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
<dialog
	bind:this={dialog}
	aria-label="Projects"
	oncancel={(e) => {
		e.preventDefault();
		ui.drawer = false;
	}}
	onclick={click}
	class="drawer m-0 h-dvh max-h-none w-[min(20rem,85vw)] max-w-none overflow-hidden rounded-r-xl bg-surface-container-low p-0 text-on-surface backdrop:bg-scrim/32"
>
	<ProjectNav {local} {pid} drawer />
</dialog>

<style>
	@media (prefers-reduced-motion: no-preference) {
		.drawer[open] {
			transition: translate 200ms cubic-bezier(0.05, 0.7, 0.1, 1);
			@starting-style {
				translate: -100% 0;
			}
		}
	}
</style>
