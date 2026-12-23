<script lang="ts">
	import { untrack, type Snippet } from 'svelte';
	import LineField from './LineField.svelte';
	import Sheet from './Sheet.svelte';
	import SheetAction from './SheetAction.svelte';

	// A sheet around one name. Enter, Esc and a click outside all keep what was typed; empty text adds nothing.
	let {
		open,
		label,
		initial = '',
		heading,
		placeholder,
		action,
		blankAllowed = false,
		plain = false,
		paused = false,
		onDone,
		onclose,
		extra
	}: {
		open: boolean;
		label: string;
		initial?: string;
		/** What the plain sheet is titled when there is no name. */
		heading?: string;
		placeholder: string;
		action: string;
		blankAllowed?: boolean;
		/** Opens on the name as a title with a Rename row; the field comes with the row. */
		plain?: boolean;
		/** Hides the sheet while a dialog answers it, keeping what was typed. */
		paused?: boolean;
		onDone: (name: string) => Promise<boolean>;
		onclose: () => void;
		extra?: Snippet;
	} = $props();

	let text = $state('');
	let input: HTMLTextAreaElement | undefined = $state();
	let busy = false;
	let editing = $state(false);

	$effect(() => {
		if (open) {
			untrack(() => {
				text = initial;
				editing = !plain;
			});
		}
	});

	$effect(() => {
		if (open && editing) queueMicrotask(() => input?.select());
	});

	// Leaving a new row's sheet empty adds nothing; Enter adds a blank one where blank is allowed.
	async function done(leaving: boolean) {
		const name = text.replace(/\s+/g, ' ').trim();
		if (busy) return;
		if (name === initial.trim() && (initial.trim() !== '' || leaving || !blankAllowed)) {
			onclose();
			return;
		}
		if (!blankAllowed && name === '') {
			onclose();
			return;
		}
		busy = true;
		try {
			if (await onDone(name)) onclose();
		} finally {
			busy = false;
		}
	}
</script>

<Sheet open={open && !paused} {label} onclose={() => done(true)}>
	{#if !editing}
		<h2 class="text-title-large truncate px-4 pt-5 pb-2">{initial || heading}</h2>
		<SheetAction icon="edit" label="Rename" onclick={() => (editing = true)} />
	{:else}
		<form
			class="flex items-end gap-2 py-2 pr-2 pl-4"
			onsubmit={(e) => {
				e.preventDefault();
				void done(false);
			}}
		>
			<LineField bind:el={input} bind:value={text} {placeholder} aria-label={placeholder} class="text-title-medium min-w-0 flex-1" />
			<button
				class="text-label-large mb-1 h-10 cursor-pointer rounded-full px-3 text-primary outline-primary hover:bg-primary/8 focus-visible:outline-2 disabled:cursor-default disabled:text-on-surface/38 disabled:hover:bg-transparent"
				disabled={!blankAllowed && text.trim() === ''}
			>
				{action}
			</button>
		</form>
	{/if}
	{@render extra?.()}
</Sheet>
