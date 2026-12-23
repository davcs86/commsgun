// Test helpers over server-rendered markup, for comparing what a page says. They scan the markup instead of matching
// it with regular expressions; nothing here sanitizes HTML for display.

/** markup without its comments, such as Svelte's hydration markers (<!---->, <!--[-->, <!--]-->). */
export function withoutComments(markup: string): string {
	let out = '';
	let at = 0;
	for (;;) {
		const open = markup.indexOf('<!--', at);
		if (open < 0) return out + markup.slice(at);
		out += markup.slice(at, open);
		const close = markup.indexOf('-->', open + 4);
		if (close < 0) return out;
		at = close + 3;
	}
}

/**
 * The text of markup: comments and tags removed, each tag but <wbr> counted as a space, runs of whitespace as one. A `>`
 * inside a quoted attribute value (a Tailwind class such as `has-[>svg]:…`) does not end its tag.
 */
export function textOf(markup: string): string {
	const html = withoutComments(markup).replaceAll('<wbr aria-hidden="true"/>', '');
	let out = '';
	let inTag = false;
	let quote = '';
	for (const c of html) {
		if (!inTag) {
			if (c === '<') inTag = true;
			else out += c;
		} else if (quote) {
			if (c === quote) quote = '';
		} else if (c === '"' || c === "'") {
			quote = c;
		} else if (c === '>') {
			inTag = false;
			out += ' ';
		}
	}
	return out.split(/\s+/).join(' ').trim();
}

/** The attributes of each `tag` element in markup, in order; a value-less attribute reads as ''. */
export function elements(markup: string, tag: string): Record<string, string>[] {
	const html = withoutComments(markup);
	const out: Record<string, string>[] = [];
	let at = 0;
	for (;;) {
		at = html.indexOf(`<${tag}`, at);
		if (at < 0) return out;
		at += tag.length + 1;
		if (!/[\s/>]/.test(html[at] ?? '')) continue;
		const attrs: Record<string, string> = {};
		for (;;) {
			while (/[\s/]/.test(html[at] ?? '')) at++;
			if (at >= html.length || html[at] === '>') break;
			let name = '';
			while (at < html.length && !/[\s=/>]/.test(html[at])) name += html[at++];
			let value = '';
			if (html[at] === '=') {
				at++;
				const quote = html[at] === '"' || html[at] === "'" ? html[at++] : '';
				while (at < html.length && (quote ? html[at] !== quote : !/[\s>]/.test(html[at])))
					value += html[at++];
				if (quote) at++;
			}
			attrs[name] = value;
		}
		out.push(attrs);
	}
}
