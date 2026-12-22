/** Whether a key press finishes a one-line field: an Enter that isn't ending an IME composition. */
export const finishes = (e: KeyboardEvent) => e.key === 'Enter' && !e.isComposing && e.keyCode !== 229;

/** The textarea's text with its newlines as spaces, the cursor left where it was. */
export function oneLine(el: HTMLTextAreaElement): string {
	if (el.value.includes('\n')) {
		const { selectionStart, selectionEnd } = el;
		el.value = el.value.replaceAll('\n', ' ');
		el.setSelectionRange(selectionStart, selectionEnd);
	}
	return el.value;
}
