<script lang="ts">
	import type { HTMLTextareaAttributes } from 'svelte/elements';
	import { autosize } from './autosize.ts';
	import { finishes, oneLine } from './line.ts';

	// One line of text that wraps and grows to five lines, then scrolls. Enter submits its form.
	// Its vertical room is a border: scrolled lines stay out of a border, not out of a padding.
	let {
		value = $bindable(''),
		el = $bindable(),
		class: classes,
		onkeydown,
		...rest
	}: { value?: string; el?: HTMLTextAreaElement } & HTMLTextareaAttributes = $props();
</script>

<textarea
	bind:this={el}
	bind:value
	use:autosize={value}
	rows="1"
	enterkeyhint="done"
	autocapitalize="sentences"
	oninput={(e) => (value = oneLine(e.currentTarget))}
	onkeydown={(e) => {
		if (finishes(e)) {
			e.preventDefault();
			e.currentTarget.form?.requestSubmit();
		}
		onkeydown?.(e);
	}}
	{...rest}
	class={['block max-h-[calc(5lh+1.5rem)] resize-none overflow-y-auto border-y-12 border-transparent bg-transparent outline-none placeholder:text-on-surface-variant', classes]}
></textarea>
