export type Press = {
	/** The lifted item's key, as its element's data-line names it. */
	key: string;
	/** The items lifted with it, right after it. */
	with?: number;
	/** In the order shown, its own among them. */
	items: HTMLElement[];
	allowed?: (slot: number) => boolean;
	/** The allowed slots are far apart: the next is taken halfway to it, and the landing place is drawn. */
	sparse?: boolean;
	/** The space above each item in an order, which its element holds as padding in the order lifted from. */
	space?: (order: string[]) => number[];
	/** How far sideways the lifted items go for a pointer moved dx at a slot. */
	shift?: (slot: number, dx: number) => number;
	/** The keys in the order the release leaves them, as the lift found them, and how far sideways the lifted ones went. */
	drop: (order: string[], lifted: string[], shift: number) => void;
	/** Where the scroller's visible top starts, below a sticky bar. */
	top?: () => number;
};

const mouseSlop = 4;
const touchSlop = 8;
const longPress = 450;
const edgeZone = 56;

function scroller(el: HTMLElement): HTMLElement | undefined {
	for (let at = el.parentElement; at; at = at.parentElement) {
		const y = getComputedStyle(at).overflowY;
		if ((y === 'auto' || y === 'scroll') && at.scrollHeight > at.clientHeight) return at;
	}
	return undefined;
}

/** A mouse moved or a touch held lifts an item; the others make room for it and the release hands over their order. */
export class Reorder {
	key: string | undefined = $state();
	slot = $state(0);
	dy = $state(0);
	dx = $state(0);
	#press: Press | undefined;
	#pointer = -1;
	#touch = false;
	#x0 = 0;
	#y0 = 0;
	#y = 0;
	#x = 0;
	#low = 0;
	#high = 0;
	#keys: string[] = [];
	#group: string[] = [];
	#others: string[] = [];
	#index = new Map<string, number>();
	#from = 0;
	#height = 0;
	#tops: number[] = [];
	#spans: number[] = [];
	/** Each item's height without its space, and its top in the order lifted from. */
	#sizes = new Map<string, number>();
	#was = new Map<string, { top: number; space: number }>();
	#laid: { slot: number; tops: Map<string, number>; space: Map<string, number> } | undefined;
	#scroller: HTMLElement | undefined;
	#scroll0 = 0;
	#timer: ReturnType<typeof setTimeout> | undefined;
	#frame = 0;
	#last = 0;
	#carry = 0;
	#done: (() => void)[] = [];

	/** Touch scroll stops once lifted, and no link drag or long-press menu takes the press. */
	surface = (node: HTMLElement) => {
		const touchmove = (e: TouchEvent) => {
			if (this.key) e.preventDefault();
		};
		const contextmenu = (e: Event) => {
			if (!this.#press || !this.#touch) return;
			e.preventDefault();
			if (!this.key) this.#lift();
		};
		const dragstart = (e: Event) => e.preventDefault();
		node.addEventListener('touchmove', touchmove, { passive: false });
		node.addEventListener('contextmenu', contextmenu);
		node.addEventListener('dragstart', dragstart);
		return () => {
			node.removeEventListener('touchmove', touchmove);
			node.removeEventListener('contextmenu', contextmenu);
			node.removeEventListener('dragstart', dragstart);
		};
	};

	look(key: string): string[] {
		if (!this.key) return ['flow-root'];
		return ['flow-root', this.lifts(key) ? 'relative z-10' : 'motion-safe:transition-transform motion-safe:duration-150'];
	}

	lifts(key: string): boolean {
		return this.key !== undefined && this.#group.includes(key);
	}

	transform(key: string): string | undefined {
		if (!this.key) return undefined;
		const x = this.lifts(key) ? this.#shift() : 0;
		return `translate(${x}px, ${this.#offset(key)}px)`;
	}

	#shift(): number {
		return this.#press?.shift?.(this.slot, this.dx) ?? 0;
	}

	#offset(key: string): number {
		if (this.lifts(key)) return this.dy;
		if (!this.#index.has(key)) return 0;
		// Its element keeps the padding it was lifted with: what it shows moves by what its space changed too.
		const { tops, space } = this.#layout(this.slot);
		const was = this.#was.get(key)!;
		return tops.get(key)! + space.get(key)! - was.top - was.space;
	}

	/** Where each item starts with the lifted ones at a slot, from the first one's top. */
	#layout(slot: number) {
		if (this.#laid?.slot === slot) return this.#laid;
		const order = [...this.#others.slice(0, slot), ...this.#group, ...this.#others.slice(slot)];
		const above = this.#press?.space?.(order);
		const tops = new Map<string, number>();
		const space = new Map<string, number>();
		let top = 0;
		order.forEach((k, i) => {
			tops.set(k, top);
			space.set(k, above?.[i] ?? 0);
			top += space.get(k)! + this.#sizes.get(k)!;
		});
		return (this.#laid = { slot, tops, space });
	}

	/** Where the lifted items will land, from the first item's top. */
	get hole(): { top: number; height: number } | undefined {
		if (!this.key || !this.#press?.sparse) return undefined;
		const { tops, space } = this.#layout(this.slot);
		const [first, last] = [this.#group[0], this.#group.at(-1)!];
		const top = tops.get(first)! + space.get(first)!;
		return { top, height: tops.get(last)! + space.get(last)! + this.#sizes.get(last)! - top };
	}

	order(): string[] {
		if (!this.key) return [];
		return [...this.#others.slice(0, this.slot), ...this.#group, ...this.#others.slice(this.slot)];
	}

	press(e: PointerEvent, press: Press): void {
		if (this.#press || !e.isPrimary || e.button !== 0 || e.ctrlKey || e.metaKey || e.shiftKey || e.altKey) return;
		this.#press = press;
		this.#pointer = e.pointerId;
		this.#touch = e.pointerType !== 'mouse';
		this.#x0 = this.#x = e.clientX;
		this.#y0 = this.#y = e.clientY;
		this.#listen(window, 'pointermove', this.#move);
		this.#listen(window, 'pointerup', this.#up);
		this.#listen(window, 'pointercancel', this.#cancel);
		this.#listen(window, 'blur', this.#cancel);
		this.#listen(window, 'keydown', this.#key, true);
		if (this.#touch) this.#timer = setTimeout(() => this.#lift(), longPress);
	}

	#listen<E extends Event>(target: Window, type: string, fn: (e: E) => void, capture = false) {
		const handler = fn as EventListener;
		target.addEventListener(type, handler, capture);
		this.#done.push(() => target.removeEventListener(type, handler, capture));
	}

	#lift() {
		const press = this.#press;
		if (!press || this.key) return;
		clearTimeout(this.#timer);
		if (press.items.some((el) => !el.isConnected)) return this.#end();
		const rects = press.items.map((el) => el.getBoundingClientRect());
		this.#keys = press.items.map((el) => el.dataset.line ?? '');
		this.#from = this.#keys.indexOf(press.key);
		if (this.#from < 0) return this.#end();
		// From one item's top to the next: what an item takes, gaps included.
		const spans = rects.map((r, i) => (i + 1 < rects.length ? rects[i + 1].top - r.top : r.height));
		const to = this.#from + 1 + (press.with ?? 0);
		const lifted = (i: number) => i >= this.#from && i < to;
		this.#group = this.#keys.slice(this.#from, to);
		this.#height = spans.slice(this.#from, to).reduce((a, b) => a + b, 0);
		this.#others = this.#keys.filter((_, i) => !lifted(i));
		this.#index = new Map(this.#others.map((k, j) => [k, j]));
		this.#spans = spans.filter((_, i) => !lifted(i));
		this.#tops = [0];
		for (const s of this.#spans) this.#tops.push(this.#tops.at(-1)! + s);
		const above = press.space?.(this.#keys);
		this.#sizes = new Map(this.#keys.map((k, i) => [k, spans[i] - (above?.[i] ?? 0)]));
		let top = 0;
		this.#was = new Map(this.#keys.map((k, i) => [k, { top: (top += spans[i]) - spans[i], space: above?.[i] ?? 0 }]));
		this.#laid = undefined;
		// Far apart slots are measured by where the lifted items would start in each.
		if (press.sparse)
			this.#tops = this.#tops.map((_, s) => {
				const { tops, space } = this.#layout(s);
				return tops.get(this.#group[0])! + space.get(this.#group[0])!;
			});
		this.#scroller = scroller(press.items[0]);
		this.#scroll0 = this.#scrollTop();
		this.#low = this.#high = this.#y;
		this.slot = this.#from;
		this.dy = this.#y - this.#y0;
		this.dx = this.#x - this.#x0;
		this.key = press.key;
		this.#last = performance.now();
		this.#frame = requestAnimationFrame(this.#tick);
	}

	#scrollTop(): number {
		return this.#scroller ? this.#scroller.scrollTop : scrollY;
	}

	#move = (e: PointerEvent) => {
		if (e.pointerId !== this.#pointer) return;
		this.#x = e.clientX;
		this.#y = e.clientY;
		if (!this.key) {
			const far = Math.hypot(e.clientX - this.#x0, e.clientY - this.#y0);
			if (!this.#touch && far > mouseSlop) this.#lift();
			else if (this.#touch && far > touchSlop) this.#end();
			return;
		}
		e.preventDefault();
		this.#follow();
	};

	#follow() {
		this.#low = Math.min(this.#low, this.#y);
		this.#high = Math.max(this.#high, this.#y);
		this.dy = this.#y - this.#y0 + this.#scrollTop() - this.#scroll0;
		this.dx = this.#x - this.#x0;
		const want = this.#tops[this.#from] + this.dy;
		// A slot is taken once the item's top passes the middle of the line just above it, as the phone's swaps.
		let best = -1;
		for (let s = 0; s < this.#tops.length; s++) {
			if (this.#press?.allowed && !this.#press.allowed(s)) continue;
			if (best >= 0 && want <= (this.#press?.sparse ? (this.#tops[best] + this.#tops[s]) / 2 : this.#tops[s] - this.#spans[s - 1] / 2)) break;
			best = s;
		}
		if (best < 0) return;
		this.slot = best;
	}

	// An edge scrolls only once the pointer has moved toward it, so an item lifted near one stays put.
	#tick = (now: number) => {
		if (!this.key) return;
		const box = this.#scroller?.getBoundingClientRect();
		const top = Math.max(box?.top ?? 0, this.#press?.top?.() ?? 0);
		const bottom = Math.min(box?.bottom ?? innerHeight, innerHeight);
		const zone = Math.min(edgeZone, (bottom - top) / 4);
		const slop = this.#touch ? touchSlop : mouseSlop;
		let depth = 0;
		if (this.#y < top + zone && this.#y < this.#high - slop) depth = -Math.min(1, (top + zone - this.#y) / zone);
		else if (this.#y > bottom - zone && this.#y > this.#low + slop) depth = Math.min(1, (this.#y - bottom + zone) / zone);
		if (depth !== 0) {
			// The phone's pace at the edge: a twentieth of the view each tenth of a second.
			this.#carry += depth * (bottom - top) * 0.05 * ((now - this.#last) / 100);
			const step = Math.trunc(this.#carry);
			if (step !== 0) {
				const before = this.#scrollTop();
				if (this.#scroller) this.#scroller.scrollTop += step;
				else scrollBy(0, step);
				this.#carry = this.#scrollTop() === before ? 0 : this.#carry - step;
				this.#follow();
			}
		} else this.#carry = 0;
		this.#last = now;
		this.#frame = requestAnimationFrame(this.#tick);
	};

	#up = (e: PointerEvent) => {
		if (e.pointerId !== this.#pointer) return;
		const press = this.#press;
		if (this.key && press) {
			this.#x = e.clientX;
			this.#y = e.clientY;
			this.#follow();
			const order = this.order();
			const lifted = this.#keys;
			const shift = this.#shift();
			this.#swallowClick();
			this.#end();
			if (shift !== 0 || order.join('\n') !== lifted.join('\n')) press.drop(order, lifted, shift);
			return;
		}
		this.#end();
	};

	#cancel = (e: Event) => {
		if (e instanceof PointerEvent && e.pointerId !== this.#pointer) return;
		if (this.key) this.#swallowClick();
		this.#end();
	};

	#key = (e: KeyboardEvent) => {
		if (!this.key) {
			this.#end();
			return;
		}
		e.preventDefault();
		e.stopPropagation();
		if (e.key === 'Escape') this.#end();
	};

	// The release also reaches the item as a click: that one neither opens it nor steps its status.
	#swallowClick() {
		const stop = (e: Event) => {
			e.preventDefault();
			e.stopPropagation();
			removeEventListener('click', stop, true);
		};
		addEventListener('click', stop, true);
		setTimeout(() => removeEventListener('click', stop, true), 400);
	}

	#end() {
		clearTimeout(this.#timer);
		cancelAnimationFrame(this.#frame);
		for (const off of this.#done.splice(0)) off();
		this.#press = undefined;
		this.#pointer = -1;
		this.#carry = 0;
		this.#laid = undefined;
		this.key = undefined;
	}
}
