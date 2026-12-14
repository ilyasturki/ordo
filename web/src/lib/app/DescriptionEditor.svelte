<script lang="ts">
	import { tick } from 'svelte';
	import { autosize } from './autosize.ts';
	import Icon from './Icon.svelte';
	import { edit, editable, type Piece } from '#lib/model/markdown.ts';
	import type { MarkdownOp } from '#lib/core/types.ts';

	let {
		value = $bindable(''),
		el = $bindable(),
		onblur,
		onkeydown
	}: {
		value?: string;
		el?: HTMLTextAreaElement;
		onblur?: () => void;
		onkeydown?: (e: KeyboardEvent) => void;
	} = $props();

	const pieces = $derived(editable(value));

	// Glyph widths must match the transparent text above, so styling here is colour and background, never weight or slant.
	function look(p: Piece): string {
		if (p.dim) return 'text-on-surface-variant opacity-60';
		const k = p.kinds;
		return [
			k.includes('heading') && 'text-primary',
			k.includes('bold') && '[text-shadow:0_0_0_currentColor,0.5px_0_0_currentColor]',
			k.includes('italic') && 'text-tertiary',
			k.includes('strike') && 'line-through',
			(k.includes('code') || k.includes('fence')) && 'rounded-xs bg-surface-container-highest',
			(k.includes('link') || k.includes('url')) && 'text-primary underline',
			k.includes('quote') && 'text-on-surface-variant',
			k.includes('checkbox') && 'text-primary',
			k.includes('rule') && 'text-outline'
		]
			.filter(Boolean)
			.join(' ');
	}

	async function apply(op: MarkdownOp, arg = ''): Promise<boolean> {
		if (!el) return false;
		const done = edit(op, el.value, el.selectionStart, el.selectionEnd, arg);
		if (!done) return false;
		if (done.text !== el.value) {
			// insertText keeps the browser's own undo; assigning the value is the fallback.
			el.select();
			if (!document.execCommand('insertText', false, done.text)) {
				value = done.text;
				await tick();
			}
		}
		el.setSelectionRange(done.start, done.end);
		return true;
	}

	const pairs = new Set(['(', '[', '`', ')', ']']);

	function key(e: KeyboardEvent) {
		onkeydown?.(e);
		if (e.defaultPrevented || e.isComposing) return;
		const mod = e.ctrlKey || e.metaKey;
		const k = e.key.toLowerCase();
		let op: MarkdownOp | undefined;
		let arg = '';
		if (mod && !e.altKey && !e.shiftKey && k === 'b') op = 'bold';
		else if (mod && !e.altKey && !e.shiftKey && k === 'i') op = 'italic';
		else if (mod && !e.altKey && !e.shiftKey && k === 'k') op = 'link';
		else if (mod && !e.altKey && !e.shiftKey && k === 'e') op = 'code';
		else if ((e.altKey && !mod && e.code === 'KeyX') || (mod && e.shiftKey && !e.altKey && e.code === 'Digit9')) op = 'checkbox';
		else if (mod && e.key === 'Enter') {
			e.preventDefault();
			el?.blur();
			return;
		} else if (e.key === 'Tab' && !mod && !e.altKey) op = e.shiftKey ? 'outdent' : 'indent';
		else if (e.key === 'Enter' && !mod && !e.altKey && !e.shiftKey) op = 'enter';
		else if (e.key === 'Backspace' && !mod && !e.altKey) op = 'backspace';
		else if (!mod && !e.altKey && pairs.has(e.key)) {
			op = 'type';
			arg = e.key;
		}
		if (!op) return;
		const typed = op;
		// The edit is decided now, before the browser acts: keep the default only when the helper declines.
		const done = el && edit(typed, el.value, el.selectionStart, el.selectionEnd, arg);
		if (!done) return;
		e.preventDefault();
		void apply(typed, arg);
	}

	const tools: { op: MarkdownOp; label: string; icon: string }[] = [
		{ op: 'bold', label: 'Bold', icon: 'B' },
		{ op: 'italic', label: 'Italic', icon: 'I' },
		{ op: 'code', label: 'Code', icon: '</>' },
		{ op: 'link', label: 'Link', icon: 'link' },
		{ op: 'checkbox', label: 'Checkbox', icon: '☑' },
		{ op: 'indent', label: 'Indent', icon: '⇥' },
		{ op: 'outdent', label: 'Outdent', icon: '⇤' }
	];

	const shared = 'text-body-large font-sans whitespace-pre-wrap break-words px-4 py-2 [font-variant-ligatures:none] [tab-size:4]';
</script>

<div class="relative">
	<pre aria-hidden="true" class={[shared, 'pointer-events-none absolute inset-0 m-0 overflow-hidden text-on-surface']}>{#each pieces as p, i (i)}<span class={look(p)}>{p.text}</span>{/each}{'\n'}</pre>
	<textarea
		bind:this={el}
		bind:value
		use:autosize={value}
		rows="1"
		aria-label="Description"
		spellcheck="true"
		{onblur}
		onkeydown={key}
		class={[shared, 'relative block w-full resize-none overflow-hidden bg-transparent text-transparent caret-on-surface outline-none selection:bg-primary/25']}
	></textarea>
</div>
<div role="toolbar" aria-label="Formatting" class="flex flex-wrap gap-1 px-3 py-1">
	{#each tools as t (t.op)}
		<button
			type="button"
			aria-label={t.label}
			title={t.label}
			tabindex="-1"
			onpointerdown={(e) => e.preventDefault()}
			onmousedown={(e) => e.preventDefault()}
			onclick={() => void apply(t.op)}
			class="text-label-large grid h-9 min-w-9 cursor-pointer place-items-center rounded-full px-2 text-on-surface-variant outline-primary hover:bg-on-surface/8 focus-visible:outline-2"
		>
			{#if t.icon === 'link'}<Icon name="link" class="size-5" />{:else}<span class={t.op === 'bold' ? 'font-bold' : t.op === 'italic' ? 'italic' : t.op === 'code' ? 'font-mono' : ''}>{t.icon}</span>{/if}
		</button>
	{/each}
</div>
